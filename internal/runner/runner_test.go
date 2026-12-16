package runner

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoginShell(t *testing.T) {
	tests := []struct {
		name  string
		shell string
		want  []string
	}{
		{name: "honors $SHELL", shell: "/bin/zsh", want: []string{"/bin/zsh"}},
		{name: "falls back when $SHELL is unset", shell: "", want: []string{"/bin/sh"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("SHELL", tc.shell)
			if got := LoginShell(); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("LoginShell() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestShellCommand(t *testing.T) {
	tests := []struct {
		name string
		argv []string
		want []string
	}{
		{
			name: "plain command name stays bare so aliases still expand",
			argv: []string{"claude-as", "alt"},
			want: []string{"/bin/zsh", "-i", "-c", `claude-as 'alt'`},
		},
		{
			name: "command name with a space is quoted",
			argv: []string{"my tool", "x"},
			want: []string{"/bin/zsh", "-i", "-c", `'my tool' 'x'`},
		},
		{
			name: "command name with a metacharacter is quoted",
			argv: []string{"evil;rm -rf /"},
			want: []string{"/bin/zsh", "-i", "-c", `'evil;rm -rf /'`},
		},
		{
			name: "absolute path stays bare",
			argv: []string{"/usr/bin/curl", "https://example.com"},
			want: []string{"/bin/zsh", "-i", "-c", `/usr/bin/curl 'https://example.com'`},
		},
		{
			name: "arguments survive as literals",
			argv: []string{"echo", "$(whoami)", "a;b", "*", "one two"},
			want: []string{"/bin/zsh", "-i", "-c", `echo '$(whoami)' 'a;b' '*' 'one two'`},
		},
		{
			name: "embedded single quote is escaped",
			argv: []string{"echo", "it's"},
			want: []string{"/bin/zsh", "-i", "-c", `echo 'it'\''s'`},
		},
		{
			name: "no arguments yields a bare command word",
			argv: []string{"claude-as"},
			want: []string{"/bin/zsh", "-i", "-c", `claude-as`},
		},
		{
			name: "empty argv falls back to the login shell",
			argv: nil,
			want: []string{"/bin/zsh"},
		},
		// Boundary cases for the bare-argv[0] charset. These pin which command
		// names stay unquoted, so widening the charset has to fail a test
		// rather than quietly changing how the shell parses the first word.
		{
			name: "leading dash stays bare",
			argv: []string{"-x"},
			want: []string{"/bin/zsh", "-i", "-c", `-x`},
		},
		{
			name: "env-assignment prefix stays bare",
			argv: []string{"FOO=bar", "cmd"},
			want: []string{"/bin/zsh", "-i", "-c", `FOO=bar 'cmd'`},
		},
		{
			name: "leading dot stays bare",
			argv: []string{".", "script.sh"},
			want: []string{"/bin/zsh", "-i", "-c", `. 'script.sh'`},
		},
		{
			name: "leading percent stays bare",
			argv: []string{"%1"},
			want: []string{"/bin/zsh", "-i", "-c", `%1`},
		},
		{
			name: "tilde is outside the charset and gets quoted",
			argv: []string{"~/bin/tool"},
			want: []string{"/bin/zsh", "-i", "-c", `'~/bin/tool'`},
		},
		{
			name: "brace is outside the charset and gets quoted",
			argv: []string{"{a,b}"},
			want: []string{"/bin/zsh", "-i", "-c", `'{a,b}'`},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("SHELL", "/bin/zsh")
			if got := ShellCommand(tc.argv); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ShellCommand(%q) = %q, want %q", tc.argv, got, tc.want)
			}
		})
	}
}

func TestProxyEnvForCredentialsDoesNotInheritPrivilegedEnvironment(t *testing.T) {
	credentials := &UserCredentials{
		uid:      ^uint32(0),
		username: "target",
		home:     "/home/target",
	}
	env := ProxyEnvForCredentials([]string{
		"AWS_SECRET_ACCESS_KEY=launcher-secret",
		"SSH_AUTH_SOCK=/run/user/0/ssh-agent",
		"SUDO_COMMAND=cli-capture",
		"HOME=/root",
		"PATH=/root/bin",
		"TERM=xterm-256color",
		"LANG=en_US.UTF-8",
	}, "127.0.0.1:8080", "/secure/ca.pem", "/secure/ca-bundle.pem", credentials)

	for _, forbidden := range []string{"AWS_SECRET_ACCESS_KEY", "SSH_AUTH_SOCK", "SUDO_COMMAND"} {
		if _, ok := environmentValue(env, forbidden); ok {
			t.Errorf("credentialed target inherited %s", forbidden)
		}
	}
	for key, want := range map[string]string{
		"HOME":          "/home/target",
		"USER":          "target",
		"LOGNAME":       "target",
		"PATH":          targetPath,
		"TERM":          "xterm-256color",
		"LANG":          "en_US.UTF-8",
		"HTTP_PROXY":    "http://127.0.0.1:8080",
		"SSL_CERT_FILE": "/secure/ca-bundle.pem",
	} {
		got, ok := environmentValue(env, key)
		if !ok || got != want {
			t.Errorf("%s = %q (present %t), want %q", key, got, ok, want)
		}
	}
}

func TestProxyEnvClearsNoProxyBypasses(t *testing.T) {
	env := ProxyEnv([]string{
		"NO_PROXY=localhost,127.0.0.1",
		"no_proxy=example.com",
	}, "127.0.0.1:8080", "/secure/ca.pem", "/secure/ca-bundle.pem")

	for _, key := range []string{"NO_PROXY", "no_proxy"} {
		if got, ok := environmentValue(env, key); !ok || got != "" {
			t.Errorf("%s = %q (present %t), want an empty override", key, got, ok)
		}
	}
}

func TestProxyEnvSplitsReplacingAndExtendingTrust(t *testing.T) {
	env := ProxyEnv(nil, "127.0.0.1:8080", "/s/ca.pem", "/s/ca-bundle.pem")
	for key, want := range map[string]string{
		"SSL_CERT_FILE":       "/s/ca-bundle.pem",
		"CURL_CA_BUNDLE":      "/s/ca-bundle.pem",
		"REQUESTS_CA_BUNDLE":  "/s/ca-bundle.pem",
		"GIT_SSL_CAINFO":      "/s/ca-bundle.pem",
		"NODE_EXTRA_CA_CERTS": "/s/ca.pem",
	} {
		if got, _ := environmentValue(env, key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
}

func TestTrustBundleKeepsTheUsersRoots(t *testing.T) {
	roots := filepath.Join(t.TempDir(), "corp.pem")
	if err := os.WriteFile(roots, []byte("CORP ROOTS"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := string(TrustBundle([]byte("MITM CA"), []string{"SSL_CERT_FILE=" + roots}))
	if got != "MITM CA\nCORP ROOTS" {
		t.Fatalf("bundle = %q, want the CA then the user's roots", got)
	}
	missing := []string{"SSL_CERT_FILE=" + filepath.Join(t.TempDir(), "none.pem")}
	if got := string(TrustBundle([]byte("MITM CA"), missing)); got != "MITM CA" {
		t.Fatalf("bundle with unreadable roots = %q, want the CA alone", got)
	}
}

func TestCommandWithFilesInheritsCADescriptor(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatalf("resolve test executable: %v", err)
	}
	caFile, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatalf("open CA descriptor: %v", err)
	}
	defer func() { _ = caFile.Close() }()

	cmd, err := command([]string{executable}, nil, nil, []*os.File{caFile})
	if err != nil {
		t.Fatalf("prepare target command: %v", err)
	}
	if len(cmd.ExtraFiles) != 1 || cmd.ExtraFiles[0] != caFile {
		t.Fatalf("target inherited files = %v, want CA descriptor", cmd.ExtraFiles)
	}
}
