// Command cli-capture launches a target CLI with its network traffic routed
// through an interception proxy, presenting a split-pane TUI: the target's
// terminal on the left, live/tamperable traffic on the right.
//
// Pass a target command to capture, filter traffic with -scope, omit the
// command to capture an interactive shell, or pass -shell to resolve shell
// aliases and functions. Use a double-dash terminator before target commands
// that take flags.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/citizen-123/cli-capture/internal/capture"
	"github.com/citizen-123/cli-capture/internal/config"
	"github.com/citizen-123/cli-capture/internal/intercept"
	"github.com/citizen-123/cli-capture/internal/ownerfile"
	"github.com/citizen-123/cli-capture/internal/proxy"
	"github.com/citizen-123/cli-capture/internal/proxy/ca"
	"github.com/citizen-123/cli-capture/internal/runner"
	"github.com/citizen-123/cli-capture/internal/scope"
	"github.com/citizen-123/cli-capture/internal/terminal"
	"github.com/citizen-123/cli-capture/internal/theme"
	"github.com/citizen-123/cli-capture/internal/transparent"
	"github.com/citizen-123/cli-capture/internal/tui"
)

// Build metadata, overridden at release time via -ldflags (such as setting
// main.version).
// GoReleaser populates these by default (see .goreleaser.yaml).
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

var errInterrupted = errors.New("interrupted")

func main() {
	if err := run(); err != nil {
		if errors.Is(err, errInterrupted) {
			os.Exit(1)
		}
		fatal("%v", err)
	}
}

func run() error {
	var (
		showVersion = flag.Bool("version", false, "print version and exit")

		listen  = flag.String("listen", "127.0.0.1:0", "proxy listen address")
		confDir = flag.String("dir", defaultDir(), "data directory: CA, sessions, exports, log")

		themeName = flag.String("theme", "", "color theme: "+strings.Join(theme.Names(), " | ")+" (default "+theme.Default+")")
		leaderKey = flag.String("leader", "", "prefix key for cli-capture commands: ctrl+space or ctrl+a … ctrl+z (default "+tui.DefaultLeader+"). Override it if your terminal or target claims the key")
	)

	// -config may be repeated and/or comma-separated; every file merges in the
	// order given, on top of the default config.
	var configs config.Paths
	flag.Var(&configs, "config", "config file(s) or preset name(s) in "+config.Dir()+"; repeatable, comma-separated")

	var (
		scopeInc = flag.String("scope", "", "intercept these (comma-separated specs; default: all). Spec: [!][field:]pattern, e.g. '*.github.com', 'path:/v1/*', 'method:=POST', 'host:~^api\\.'")
		scopeExc = flag.String("exclude", "", "never intercept these (comma-separated specs); wins over -scope")

		mitmInc = flag.String("mitm", "", "MITM only these TLS hosts (comma-separated specs; default: all)")
		mitmExc = flag.String("no-mitm", "", "pass these TLS hosts through without decrypting (comma-separated specs)")

		transparentAddr  = flag.String("transparent", "", "also run a transparent-redirect listener at this address (Linux, needs root+nftables); empty = off")
		transparentUID   = flag.Int("transparent-uid", -1, "uid assigned to the target and redirected when -transparent-apply is used")
		transparentApply = flag.Bool("transparent-apply", false, "actually install/remove the nftables redirect (needs root); otherwise the rules are only logged")

		loadPath = flag.String("load", "", "preload a saved capture session (JSON) into the flow list")

		useShell = flag.Bool("shell", false, "run the target through $SHELL -ic so aliases and shell functions resolve")
	)
	flag.Parse()

	if *showVersion {
		fmt.Printf("cli-capture %s (commit %s, built %s)\n", version, commit, date)
		return nil
	}

	if err := validateListenerAddresses(*listen, *transparentAddr); err != nil {
		return err
	}

	argv := flag.Args()
	// Record whether argv came from the user for later error hints. An explicit
	// command may be a shell alias, while a derived one points to a broken $SHELL.
	namedTarget := len(argv) > 0
	if len(argv) == 0 {
		if *useShell {
			return fmt.Errorf("-shell needs a command: cli-capture -shell -- <command> [args...]")
		}
		argv = runner.LoginShell() // bare launch: an interactive shell as the target
	} else if *useShell {
		argv = runner.ShellCommand(argv)
	}

	var (
		secureState *ownerfile.StateDir
		stateDir    = *confDir
		err         error
	)
	if *transparentAddr != "" && *transparentApply {
		if os.Geteuid() != 0 {
			return fmt.Errorf("transparent: applying rules needs root (CAP_NET_ADMIN)")
		}
		secureState, err = ownerfile.OpenRootStateDir(*confDir)
		if err != nil {
			return fmt.Errorf("secure transparent state directory: %w", err)
		}
		defer func() { _ = secureState.Close() }()
		stateDir = secureState.Path()
	}

	// Establish the private diagnostics destination before configuration emits
	// anything. fatal writes directly to stderr, so failures opening this file
	// and later startup validation errors remain visible to the operator.
	logPath := filepath.Join(stateDir, "cli-capture.log")
	var logf *os.File
	if secureState != nil {
		logf, err = openPrivilegedStartupLog(secureState)
	} else {
		logf, err = openStartupLog(stateDir)
	}
	if err != nil {
		return fmt.Errorf("open log %s: %v", logPath, err)
	}
	log.SetOutput(logf)
	defer func() { _ = logf.Close() }()

	// User configuration: theme and keymap. Loaded before anything renders, and
	// fatal on error: a config that half-applied would be worse than a refusal.
	cfg, err := config.Load(configs, stateDir)
	if err != nil {
		return fmt.Errorf("%v", err)
	}
	log.Printf("config: %s", cfg.Describe())

	if *themeName != "" {
		cfg.Theme.Base = *themeName // the flag overrides the file
	}
	palette, err := theme.Resolve(cfg.Theme.Base, cfg.Theme.Colors, cfg.Theme.Glyphs, cfg.Theme.Border)
	if err != nil {
		return fmt.Errorf("%v", err)
	}
	if os.Getenv("NO_COLOR") != "" {
		palette = palette.Colorless()
		log.Printf("theme: %s (NO_COLOR set — colors stripped)", palette.Name)
	} else {
		log.Printf("theme: %s", palette.Name)
	}
	tui.ApplyTheme(palette)

	if *leaderKey != "" {
		cfg.Keys.Leader = *leaderKey // the flag overrides the file
	}
	keys, err := tui.NewKeyMap(cfg.Keys.Leader, cfg.Keys.Bindings)
	if err != nil {
		return fmt.Errorf("%v", err)
	}
	log.Printf("keys: leader %s", keys.LeaderName)

	var authority *ca.CA
	if secureState != nil {
		authority, err = ca.LoadOrCreateSecure(secureState)
	} else {
		authority, err = ca.LoadOrCreate(stateDir)
	}
	if err != nil {
		return fmt.Errorf("ca: %v", err)
	}
	caFile := filepath.Join(stateDir, "ca.pem")
	bundleFile := filepath.Join(stateDir, "ca-bundle.pem")
	trustEnv := os.Environ()
	if secureState != nil {
		// The caller controls the certificate file variable. Root would read
		// and publish whatever file it points at. Use the system roots only.
		trustEnv = nil
	}
	bundle := runner.TrustBundle(authority.CertPEM(), trustEnv)
	if secureState != nil {
		// The target runs as another user and cannot read root's state
		// directory. It gets public copies in a readable temp directory.
		// Paths, unlike inherited descriptors, still work in its children.
		publicDir, err := writePublicTrust(authority.CertPEM(), bundle)
		if err != nil {
			return fmt.Errorf("write CA for target: %w", err)
		}
		defer func() { _ = os.RemoveAll(publicDir) }()
		caFile = filepath.Join(publicDir, "ca.pem")
		bundleFile = filepath.Join(publicDir, "ca-bundle.pem")
	} else if err := ownerfile.Write(bundleFile, bundle); err != nil {
		return fmt.Errorf("write CA bundle: %w", err)
	}

	store := capture.NewStore()
	if *loadPath != "" {
		flows, err := capture.LoadFile(*loadPath)
		if err != nil {
			return fmt.Errorf("load session: %v", err)
		}
		for _, f := range flows {
			store.Add(f)
		}
		log.Printf("preloaded %d flows from %s", len(flows), *loadPath)
	}
	engine := intercept.NewEngine()

	// Interception scope: an allowlist when -scope is given, otherwise
	// intercept-all (excludes still apply). Excludes always win over includes.
	interceptScope, err := buildScope(*scopeInc, *scopeExc)
	if err != nil {
		return fmt.Errorf("scope: %v", err)
	}
	engine.SetScope(interceptScope)
	log.Printf("intercept scope: %s", interceptScope.Describe())

	// Transport engine.
	px := proxy.New(store, authority, engine)

	// MITM policy: MITM everything unless -mitm restricts it; -no-mitm passes
	// listed TLS hosts through blind.
	mitmScope, err := buildScope(*mitmInc, *mitmExc)
	if err != nil {
		return fmt.Errorf("mitm policy: %v", err)
	}
	px.SetMITMPolicy(mitmScope)
	log.Printf("mitm policy: %s", mitmScope.Describe())

	var (
		targetCredentials *runner.UserCredentials
		target            *runner.Target
		screen            terminal.Emulator
		prog              *tea.Program
	)
	return executeCapture(captureLifecycle{
		startProxy: func() error {
			if err := px.Listen(*listen); err != nil {
				return fmt.Errorf("proxy listen: %v", err)
			}
			go px.Serve()
			log.Printf("proxy listening on %s", px.Addr())
			return nil
		},
		closeProxy: func() { _ = px.Close() },
		startTransparent: func() (transparentLifecycle, error) {
			targetCredentials, err = transparentTargetCredentials(*transparentAddr, *transparentApply, *transparentUID)
			if err != nil {
				return transparentLifecycle{}, fmt.Errorf("%v", err)
			}

			if *transparentAddr == "" {
				return transparentLifecycle{}, nil
			}

			tl, err := transparent.Listen(*transparentAddr)
			if err != nil {
				return transparentLifecycle{}, fmt.Errorf("transparent listen: %v", err)
			}
			lifecycle := transparentLifecycle{
				closeListener: func() { _ = tl.Close() },
			}
			go tl.Serve(func(conn net.Conn, dst string) { px.HandleTransparent(conn, dst) })

			if !*transparentApply {
				logTransparentSetup(tl, *transparentUID)
				return lifecycle, nil
			}

			_, portStr, _ := net.SplitHostPort(tl.Addr())
			port, _ := strconv.Atoi(portStr)
			ruleState, backend, err := applyTransparentRedirect(func() (func() error, string, error) {
				return transparent.ApplyRedirect(port, *transparentUID)
			})
			lifecycle.teardown = ruleState.teardown
			lifecycle.signals = ruleState.signals
			lifecycle.stopSignals = ruleState.stopSignals
			if err != nil {
				return lifecycle, fmt.Errorf("transparent apply: %v", err)
			}
			log.Printf("transparent: applied via %s", backend)
			log.Printf("transparent: nftables redirect applied (uid %d → %s)", *transparentUID, tl.Addr())
			return lifecycle, nil
		},
		startTarget: func() error {
			// Log the resolved argv. With a bare launch or -shell it is derived
			// rather than typed, and logging it records what actually ran.
			log.Printf("target: %s", strings.Join(argv, " "))
			env := runner.ProxyEnvForCredentials(os.Environ(), px.Addr(), caFile, bundleFile, targetCredentials)
			target, err = runner.Start(argv, env, targetCredentials)
			if err == nil {
				return nil
			}
			if errors.Is(err, runner.ErrTargetNotFound) {
				if namedTarget {
					return fmt.Errorf("start target: %v — if it is a shell alias or function, re-run with -shell (or launch a bare shell: cli-capture)", err)
				}
				return fmt.Errorf("start target: %v — $SHELL does not name an executable; fix it, or pass a target: cli-capture -- <command>", err)
			}
			return fmt.Errorf("start target: %v", err)
		},
		closeTarget: func() { _ = target.Close() },
		startTerminal: func() {
			// Closing the emulator stops its reply pump before closing the target
			// releases the PTY. executeCapture registers them in that order.
			screen = terminal.NewVT(80, 24, target.Pty)
			ptyCh := make(chan struct{}, 1)
			pauseCh := make(chan tui.Paused, 16)
			engine.OnPause(func(token intercept.PauseToken, f *capture.Flow, msg *capture.Message) {
				pauseCh <- tui.Paused{Token: token, Flow: f, Msg: msg}
			})
			go pumpPTY(target, screen, ptyCh)

			feeds := tui.Feeds{Events: store.Subscribe(), Pty: ptyCh, Pause: pauseCh}
			model := tui.New(store, engine, target, screen, feeds, filepath.Join(stateDir, "session.json")).WithKeys(keys)
			prog = tea.NewProgram(model, tea.WithAltScreen(), tea.WithMouseCellMotion())
			go func() {
				_ = target.Wait()
				prog.Quit()
			}()
		},
		closeTerminal: func() {
			if err := screen.Close(); err != nil {
				log.Printf("Encountered %v while closing the terminal emulator.", err)
			}
		},
		runProgram: func(sigCh <-chan os.Signal) error {
			return runProgram(
				func() error {
					final, err := prog.Run()
					if model, ok := final.(tui.Model); ok {
						model.Close()
					}
					return err
				},
				prog.Quit,
				sigCh,
			)
		},
	})
}

type captureLifecycle struct {
	startProxy       func() error
	closeProxy       func()
	startTransparent func() (transparentLifecycle, error)
	startTarget      func() error
	closeTarget      func()
	startTerminal    func()
	closeTerminal    func()
	runProgram       func(<-chan os.Signal) error
}

type transparentLifecycle struct {
	closeListener func()
	teardown      func()
	signals       <-chan os.Signal
	stopSignals   func()
}

// validateListenerAddresses rejects unsafe listener addresses before startup
// creates any state or opens a socket.
func validateListenerAddresses(proxyAddr, transparentAddr string) error {
	if err := proxy.ValidateListenAddress(proxyAddr); err != nil {
		return fmt.Errorf("proxy listen: %w", err)
	}
	if transparentAddr == "" {
		return nil
	}
	if err := transparent.ValidateListenAddress(transparentAddr); err != nil {
		return fmt.Errorf("transparent listen: %w", err)
	}
	return nil
}

// captureSignals end a capture through its teardown. SIGHUP arrives when the
// terminal window closes, and SIGQUIT comes from Ctrl+\, so both are caught
// too. Otherwise the default action would kill the process with redirect
// rules still installed.
var captureSignals = []os.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT}

// applyTransparentRedirect starts signal delivery before the first firewall
// command. A SIGTERM received while rules are being installed is retained until
// runProgram exits through executeCapture's teardown boundary.
func applyTransparentRedirect(apply func() (func() error, string, error)) (transparentLifecycle, string, error) {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, captureSignals...)
	lifecycle := transparentLifecycle{
		signals:     signals,
		stopSignals: func() { signal.Stop(signals) },
	}

	teardown, backend, err := apply()
	if err != nil {
		return lifecycle, backend, err
	}
	if teardown == nil {
		return lifecycle, backend, errors.New("transparent: rule application returned no teardown")
	}
	lifecycle.teardown = func() { _ = teardown() }
	return lifecycle, backend, nil
}

func executeCapture(lifecycle captureLifecycle) error {
	if err := lifecycle.startProxy(); err != nil {
		return err
	}
	defer lifecycle.closeProxy()

	transparentState, err := lifecycle.startTransparent()
	// Keep signal delivery active until listener closure and firewall teardown
	// finish, so a second SIGTERM cannot end the process with rules left
	// installed.
	if transparentState.stopSignals != nil {
		defer transparentState.stopSignals()
	}
	if transparentState.teardown != nil {
		defer transparentState.teardown()
	}
	if transparentState.closeListener != nil {
		defer transparentState.closeListener()
	}
	if err != nil {
		return err
	}

	if err := lifecycle.startTarget(); err != nil {
		return err
	}
	defer lifecycle.closeTarget()

	lifecycle.startTerminal()
	defer lifecycle.closeTerminal()

	return lifecycle.runProgram(transparentState.signals)
}

func runProgram(run func() error, quit func(), sigCh <-chan os.Signal) error {
	if sigCh == nil {
		if err := run(); err != nil {
			return fmt.Errorf("tui: %w", err)
		}
		return nil
	}

	interrupted := make(chan struct{}, 1)
	done := make(chan struct{})
	handlerDone := make(chan struct{})
	go func() {
		defer close(handlerDone)
		select {
		case <-sigCh:
			quit()
			interrupted <- struct{}{}
		case <-done:
		}
	}()

	runErr := run()
	close(done)
	<-handlerDone
	if runErr != nil {
		return fmt.Errorf("tui: %w", runErr)
	}
	select {
	case <-interrupted:
		return errInterrupted
	default:
		return nil
	}
}

// pumpPTY copies child output into the terminal screen and nudges the UI to
// re-render. The nudge is coalesced (non-blocking send into a size-1 channel)
// so a chatty child can't outpace the render loop.
func pumpPTY(target *runner.Target, screen terminal.Emulator, notify chan<- struct{}) {
	buf := make([]byte, 32*1024)
	for {
		n, err := target.Pty.Read(buf)
		if n > 0 {
			_, _ = screen.Write(buf[:n])
			select {
			case notify <- struct{}{}:
			default:
			}
		}
		if err != nil {
			return
		}
	}
}

// buildScope assembles a scope Set from comma-separated include/exclude specs.
// When no includes are given the default action is Include (match everything
// not excluded, a denylist); when includes are present the default flips to
// Exclude (match only what is included, an allowlist). Excludes are ordered
// first so they win over overlapping includes.
func buildScope(includes, excludes string) (*scope.Set, error) {
	inc := config.Split(includes)
	return scope.Build(inc, config.Split(excludes), len(inc) == 0)
}

// transparentTargetCredentials selects a child identity only for automatic
// transparent-rule application. Manual rules and ordinary proxy mode leave the
// target's credentials untouched.
func transparentTargetCredentials(addr string, apply bool, uid int) (*runner.UserCredentials, error) {
	return transparentTargetCredentialsWithLookup(addr, apply, uid, runner.LookupUserCredentials)
}

func transparentTargetCredentialsWithLookup(
	addr string,
	apply bool,
	uid int,
	lookup func(int) (*runner.UserCredentials, error),
) (*runner.UserCredentials, error) {
	if addr == "" || !apply {
		return nil, nil
	}
	if uid < 0 {
		return nil, fmt.Errorf("transparent: -transparent-apply requires -transparent-uid")
	}
	if uid == 0 {
		return nil, fmt.Errorf("transparent: -transparent-uid must name a non-root user so proxy traffic is not redirected")
	}
	credentials, err := lookup(uid)
	if err != nil {
		return nil, fmt.Errorf("transparent: resolve -transparent-uid %d: %w", uid, err)
	}
	return credentials, nil
}

// writePublicTrust writes the CA certificate and trust bundle, both public,
// into a new directory any user can read, and returns its path.
func writePublicTrust(caPEM, bundle []byte) (string, error) {
	// Not $TMPDIR: pam_tmpdir gives root a private one the target cannot enter.
	dir, err := os.MkdirTemp("/tmp", "cli-capture-ca-")
	if err != nil {
		return "", err
	}
	// MkdirTemp creates 0700, and the umask may narrow file modes.
	err = os.Chmod(dir, 0o755)
	for name, data := range map[string][]byte{"ca.pem": caPEM, "ca-bundle.pem": bundle} {
		path := filepath.Join(dir, name)
		if err == nil {
			err = os.WriteFile(path, data, 0o644)
		}
		if err == nil {
			err = os.Chmod(path, 0o644)
		}
	}
	if err != nil {
		_ = os.RemoveAll(dir)
		return "", err
	}
	return dir, nil
}

// logTransparentSetup records the firewall commands the user must run (as root)
// to redirect their target's traffic into the transparent listener. It goes to
// the log file because the TUI uses the whole terminal; the privileged setup is
// inherently a separate, out-of-band step.
func logTransparentSetup(tl *transparent.Listener, uid int) {
	_, portStr, _ := net.SplitHostPort(tl.Addr())
	port, _ := strconv.Atoi(portStr)

	namespace, err := transparent.NewRuleNamespace()
	if err != nil {
		log.Printf("transparent: cannot generate isolated firewall rules: %v", err)
		return
	}

	type ruleCommands struct {
		bin      string
		redirect [][]string
		flush    [][]string
	}
	// Show commands for whichever backend is available, defaulting to nft.
	bin := "nft"
	commands := []ruleCommands{{
		bin:      bin,
		redirect: transparent.NFTRedirect(namespace, port, uid),
		flush:    transparent.NFTFlush(namespace),
	}}
	if be, err := transparent.DetectBackend(); err == nil {
		bin = be.Bin
		commands = []ruleCommands{{
			bin:      be.Bin,
			redirect: be.Redirect(namespace, port, uid),
			flush:    be.Flush(namespace),
		}}
		if be.IPv6Bin != "" {
			commands = append(commands, ruleCommands{
				bin:      be.IPv6Bin,
				redirect: be.IPv6Redirect(namespace, port, uid),
				flush:    be.IPv6Flush(namespace),
			})
		}
	}

	log.Printf("transparent: listening on %s (needs root + %s to redirect)", tl.Addr(), bin)
	if uid < 0 {
		log.Printf("transparent: pass -transparent-uid <uid> and run the target as that uid; rules:")
	} else {
		log.Printf("transparent: as root, redirect uid %d with:", uid)
	}
	for _, command := range commands {
		for _, line := range transparent.Shell(command.bin, command.redirect) {
			log.Printf("  %s", line)
		}
	}
	var teardown []string
	for index := len(commands) - 1; index >= 0; index-- {
		teardown = append(teardown, transparent.Shell(commands[index].bin, commands[index].flush)...)
	}
	log.Printf("transparent: teardown: %s", strings.Join(teardown, " && "))
}

func defaultDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".cli-capture"
	}
	return filepath.Join(home, ".cli-capture")
}

// openStartupLog creates the data directory before the CA needs it and narrows
// an existing directory just as LoadOrCreate in package ca does. It opens the
// log in append mode so an early validation failure cannot destroy prior
// diagnostics. The explicit chmod also repairs a log created by an older
// version with a permissive Unix mode. OpenFile's mode applies only when the
// file is new.
func openStartupLog(dir string) (*os.File, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "cli-capture.log")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	if err := f.Chmod(0o600); err != nil {
		_ = f.Close()
		return nil, err
	}
	return f, nil
}

// openPrivilegedStartupLog appends diagnostics through the verified state
// directory descriptor so a pre-existing symlink cannot redirect root output.
func openPrivilegedStartupLog(dir *ownerfile.StateDir) (*os.File, error) {
	return dir.AppendFile("cli-capture.log", 0o600)
}

func fatal(format string, a ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", a...)
	os.Exit(1)
}
