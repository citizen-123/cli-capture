// Package runner launches the target CLI inside a pseudo-terminal so it behaves
// exactly as it would in a normal terminal (colors, prompts, TUIs), while its
// network environment is rewritten to route through our proxy and trust our CA.
package runner

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"github.com/creack/pty"

	"github.com/citizen-123/cli-capture/internal/shellquote"
)

// ErrTargetNotFound reports that a target name did not resolve to an
// executable on $PATH. Callers match it with error inspection to offer the
// remedy their interface actually provides.
var ErrTargetNotFound = errors.New("not found in $PATH")

// Target is a running child process attached to a PTY.
type Target struct {
	Cmd  *exec.Cmd
	Pty  *os.File // read child output here; write keystrokes here
	done chan error
}

// ProxyEnv augments base (typically the current process environment) with the
// variables that make well-behaved HTTP(S) clients route through proxyAddr and
// trust the MITM CA. Curl, Python requests and git replace their trust store
// with the configured file. Those variables point at bundleFile: the CA plus
// the system roots from TrustBundle. Node adds its extra-certificates file to
// its own roots, and that variable points at caFile alone.
func ProxyEnv(base []string, proxyAddr, caFile, bundleFile string) []string {
	proxyURL := "http://" + proxyAddr
	inject := map[string]string{
		"HTTP_PROXY":          proxyURL,
		"HTTPS_PROXY":         proxyURL,
		"http_proxy":          proxyURL,
		"https_proxy":         proxyURL,
		"ALL_PROXY":           proxyURL,
		"all_proxy":           proxyURL,
		"NO_PROXY":            "", // clear so nothing opts out silently
		"no_proxy":            "",
		"SSL_CERT_FILE":       bundleFile, // OpenSSL / curl
		"CURL_CA_BUNDLE":      bundleFile,
		"REQUESTS_CA_BUNDLE":  bundleFile, // Python requests
		"NODE_EXTRA_CA_CERTS": caFile,     // Node.js
		"GIT_SSL_CAINFO":      bundleFile, // git
		"CLI_CAPTURE_ACTIVE":  "1",        // marker so a target can detect capture
	}
	out := make([]string, 0, len(base)+len(inject))
	// Keep every base var except the ones we are about to set ourselves.
	for _, kv := range base {
		if _, override := inject[envKey(kv)]; !override {
			out = append(out, kv)
		}
	}
	for k, v := range inject {
		out = append(out, k+"="+v)
	}
	return out
}

// ProxyEnvForCredentials applies proxy settings to the target environment. A
// child running as another account receives only account identity, a known PATH,
// and terminal/locale settings that preserve interactive behavior; it never
// inherits the launching account's credentials or process-control variables.
func ProxyEnvForCredentials(base []string, proxyAddr, caFile, bundleFile string, credentials *UserCredentials) []string {
	if credentials == nil || credentials.uid == uint32(os.Geteuid()) {
		return ProxyEnv(base, proxyAddr, caFile, bundleFile)
	}
	return ProxyEnv(targetAccountEnv(base, credentials), proxyAddr, caFile, bundleFile)
}

// systemRootFiles are the CA bundle locations crypto/x509 reads on Linux, plus
// the macOS bundle that OpenSSL and curl use.
var systemRootFiles = []string{
	"/etc/ssl/certs/ca-certificates.crt",                // Debian, Ubuntu, Arch
	"/etc/pki/tls/certs/ca-bundle.crt",                  // Fedora, RHEL
	"/etc/ssl/ca-bundle.pem",                            // openSUSE
	"/etc/pki/tls/cacert.pem",                           // OpenELEC
	"/etc/pki/ca-trust/extracted/pem/tls-ca-bundle.pem", // CentOS, RHEL 7
	"/etc/ssl/cert.pem",                                 // Alpine, macOS
}

// TrustBundle returns caPEM followed by the roots the child would otherwise
// trust: the OpenSSL certificate file named in env, else the first system
// bundle found.
// Without the system roots, hosts excluded from MITM fail verification. The CA
// alone is returned when no bundle is readable.
func TrustBundle(caPEM []byte, env []string) []byte {
	candidates := systemRootFiles
	if f, ok := environmentValue(env, "SSL_CERT_FILE"); ok && f != "" {
		candidates = []string{f}
	}
	for _, path := range candidates {
		roots, err := os.ReadFile(path)
		if err == nil && len(roots) > 0 {
			bundle := append(bytes.Clone(caPEM), '\n')
			return append(bundle, roots...)
		}
	}
	return caPEM
}

const targetPath = "/usr/local/bin:/usr/bin:/bin"

func targetAccountEnv(base []string, credentials *UserCredentials) []string {
	env := []string{
		"HOME=" + credentials.home,
		"USER=" + credentials.username,
		"LOGNAME=" + credentials.username,
		"PATH=" + targetPath,
	}
	for _, key := range []string{"TERM", "COLORTERM", "NO_COLOR", "LANG", "LC_ALL", "LC_CTYPE"} {
		if value, ok := environmentValue(base, key); ok {
			env = append(env, key+"="+value)
		}
	}
	return env
}

func environmentValue(env []string, key string) (string, bool) {
	prefix := key + "="
	for i := len(env) - 1; i >= 0; i-- {
		if strings.HasPrefix(env[i], prefix) {
			return strings.TrimPrefix(env[i], prefix), true
		}
	}
	return "", false
}

// LoginShell returns the argv for the user's interactive shell, used as the
// default target when no command is given. Falls back to /bin/sh when $SHELL is
// unset. No -l: a nested login shell re-runs .zprofile/.zlogin, which the parent
// already ran; a PTY-attached shell is interactive on its own, so .zshrc (and
// its functions) load without any flag.
func LoginShell() []string {
	sh := os.Getenv("SHELL")
	if sh == "" {
		sh = "/bin/sh"
	}
	return []string{sh}
}

// ShellCommand wraps argv into an interactive-shell invocation so that shell
// functions, aliases, and rc-file PATH entries resolve when direct PATH lookup
// cannot see them. It returns an argv slice invoking the user's shell with
// -i -c and the quoted command string.
//
// Escape hatch: this deliberately builds a shell command string instead of
// passing arguments directly to exec. That opt-in behavior is the feature
// because resolving a name only the user's shell knows requires running that
// shell. The string comes from the user's own argv typed at their own terminal.
// No privilege or trust boundary is crossed. It requires the -shell flag, and
// the default path uses direct exec with zero shell parsing.
func ShellCommand(argv []string) []string {
	if len(argv) == 0 {
		return LoginShell()
	}
	// argv[0] remains bare when it is a plain word. In zsh, quoting any part of
	// a word suppresses alias expansion. A quoted command name would still find
	// a function, yet it would silently miss a user's alias. The allowed
	// charset is narrow enough that a bare argv[0] cannot contain a
	// metacharacter.
	parts := make([]string, 0, len(argv))
	if plainWord.MatchString(argv[0]) {
		parts = append(parts, argv[0])
	} else {
		parts = append(parts, shellquote.Single(argv[0]))
	}
	// Arguments are always quoted so the shell treats every byte literally.
	for _, a := range argv[1:] {
		parts = append(parts, shellquote.Single(a))
	}
	return append(LoginShell(), "-i", "-c", strings.Join(parts, " "))
}

// plainWord matches a command name made only of safe unquoted characters.
var plainWord = regexp.MustCompile(`^[A-Za-z0-9_.:@%+=/-]+$`)

// Start launches argv[0] with argv[1:] under a PTY, using env for its
// environment. Non-nil credentials run the child as that user. Only the child
// changes identity, and the cli-capture process is unchanged. Each file is
// inherited by the child as descriptor 3 onward, read-only by convention, so a
// dropped target can read a root-private CA through /proc/self/fd. Read and
// write child I/O via the returned Pty field.
func Start(argv []string, env []string, credentials *UserCredentials, files ...*os.File) (*Target, error) {
	return start(argv, env, credentials, files, pty.Start)
}

func start(
	argv []string,
	env []string,
	credentials *UserCredentials,
	files []*os.File,
	startPTY func(*exec.Cmd) (*os.File, error),
) (*Target, error) {
	cmd, err := command(argv, env, credentials, files)
	if err != nil {
		return nil, err
	}
	ptmx, err := startPTY(cmd)
	if err != nil {
		if credentials != nil {
			return nil, fmt.Errorf("runner: start target with uid %d gid %d: %w", credentials.uid, credentials.gid, err)
		}
		return nil, err
	}
	t := &Target{Cmd: cmd, Pty: ptmx, done: make(chan error, 1)}
	go func() { t.done <- cmd.Wait() }()
	return t, nil
}

func command(
	argv []string,
	env []string,
	credentials *UserCredentials,
	files []*os.File,
) (*exec.Cmd, error) {
	if len(argv) == 0 {
		return nil, fmt.Errorf("runner: empty command")
	}
	// Resolve up front so the caller can tell an unresolvable name apart from a
	// PTY failure and suggest the remedy, exec's own "executable file not
	// found" says nothing about aliases and functions, which is what the name
	// usually turns out to be. The remedy itself is CLI wording, so it stays in
	// the command layer.
	if _, err := exec.LookPath(argv[0]); err != nil {
		return nil, fmt.Errorf("%q: %w", argv[0], ErrTargetNotFound)
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Env = env
	for _, file := range files {
		if file == nil {
			return nil, fmt.Errorf("runner: nil inherited file")
		}
	}
	cmd.ExtraFiles = append([]*os.File(nil), files...)
	if err := configureUserCredentials(cmd, credentials); err != nil {
		return nil, fmt.Errorf("runner: configure target credentials: %w", err)
	}
	return cmd, nil
}

// Resize propagates a terminal size change to the child.
func (t *Target) Resize(rows, cols uint16) error {
	return pty.Setsize(t.Pty, &pty.Winsize{Rows: rows, Cols: cols})
}

// Wait blocks until the child exits.
func (t *Target) Wait() error { return <-t.done }

// Close kills the child process and releases the PTY.
func (t *Target) Close() error {
	if t.Cmd.Process != nil {
		_ = t.Cmd.Process.Kill()
	}
	return t.Pty.Close()
}

func envKey(kv string) string {
	for i := 0; i < len(kv); i++ {
		if kv[i] == '=' {
			return kv[:i]
		}
	}
	return kv
}
