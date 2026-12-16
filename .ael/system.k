import ael
import ael.impl
import ael.ref

# Sources: README.md, docs/explanation/architecture.md (component map, data flow,
# concurrency model, TLS design, -shell quoting), package doc comments in
# internal/intercept, internal/protocol, internal/capture, internal/ownerfile,
# and .github/workflows/ci.yml (build, vet, `go test -race`).

# =============================================================================
# Components
# =============================================================================

ael.Component("cli") {
    runtime = "go_main_package"
    title = "CLI entrypoint"
    statement = "Parses flags, loads config and CA, wires proxy, runner, store and TUI together, and owns process lifecycle and teardown ordering."
    uses = [
        ael.Use(ref.component("proxy")) { purpose = "Starts the intercepting proxy listener and sets MITM policy." }
        ael.Use(ref.component("ca")) { purpose = "Loads or creates the local CA and writes its PEM for the child trust variables." }
        ael.Use(ref.component("transparent")) { purpose = "Optionally starts the redirect listener and applies or logs netfilter rules." }
        ael.Use(ref.component("runner")) { purpose = "Launches the target in a PTY with proxy env and optional transparent-uid credentials." }
        ael.Use(ref.component("terminal")) { purpose = "Creates the VT emulator that the PTY pump writes into." }
        ael.Use(ref.component("capture")) { purpose = "Creates the flow Store and preloads a saved session." }
        ael.Use(ref.component("intercept")) { purpose = "Creates the intercept engine and installs its scope." }
        ael.Use(ref.component("scope")) { purpose = "Compiles -scope/-exclude and -mitm/-no-mitm specs." }
        ael.Use(ref.component("config")) { purpose = "Loads user config (theme, leader, keymap)." }
        ael.Use(ref.component("theme")) { purpose = "Resolves the selected color theme." }
        ael.Use(ref.component("tui")) { purpose = "Runs the bubbletea program." }
    ]
}

# --- Transport capture: getting bytes off the wire ---

ael.Component("transport") {
    title = "Transport capture"
    statement = "Accepts target connections (proxy-env or transparent redirect), terminates TLS and hands bytes to protocol parsers."
    rationale = "Kept orthogonal to protocol parsing so a new protocol needs only a protocol.Protocol and a Register call (architecture.md)."
}

ael.Component("proxy") {
    parent = ref.component("transport")
    title = "Intercepting proxy"
    statement = "HTTP CONNECT proxy with TLS MITM, ALPN split between the h2 bridge and the byte-level bridge, and upstream forwarding."
    uses = [
        ael.Use(ref.component("ca")) { purpose = "Mints per-SNI leaf certificates for MITM." }
        ael.Use(ref.component("protocol")) { purpose = "Detects and parses post-TLS bytes and frames gRPC on the h2 path." }
        ael.Use(ref.component("capture")) { purpose = "Creates flows, mutates them in place and calls Store.Touch." }
        ael.Use(ref.component("scope")) { purpose = "Evaluates the MITM host policy." }
    ]
    preserves = [ref.invariant("listeners_loopback_only")]
}

ael.Component("ca") {
    parent = ref.component("transport")
    title = "Local CA"
    statement = "Generates or loads the local MITM CA keypair under the data dir and signs per-SNI leaf certificates."
}

ael.Component("transparent") {
    parent = ref.component("transport")
    title = "Transparent redirect"
    statement = "Linux nftables/iptables redirect rules for one target uid and SO_ORIGINAL_DST recovery for programs that ignore proxy variables."
    preserves = [ref.invariant("listeners_loopback_only")]
}

# --- Parsing and the flow model ---

ael.Component("protocol") {
    title = "Protocol parsers"
    statement = "Byte-level detection and parsing of HTTP/1.1, HTTP/2, gRPC, WebSocket and raw TCP into captured flows."
    implements = [ref.interface("protocol_plugin"), ref.interface("grpc_framing"), ref.interface("websocket_framing")]
    consumes = [ref.interface("tamperer")]
    uses = [ael.Use(ref.component("capture")) { purpose = "Fills Flow and Message records as bytes are parsed." }]
    preserves = [ref.invariant("wire_frames_round_trip")]
    forbids = [
        ael.Forbid(ref.component("intercept")) { reason = "Parsers see interception only through the narrow protocol.Tamperer interface (protocol.go, intercept.go package doc)." }
        ael.Forbid(ref.component("transport")) { reason = "Transport capture and protocol parsing are kept strictly orthogonal; parsers must not know how a connection arrived (architecture.md)." }
        ael.Forbid(ref.component("tui")) { reason = "Adding a protocol must not require terminal UI changes, and parsers run on connection goroutines, not the UI loop (architecture.md)." }
    ]
}

ael.Component("capture") {
    title = "Flow model and store"
    statement = "Flow and Message model, thread-safe Store with change events, content-encoding codecs, and session save/load."
    implements = [ref.interface("session_json")]
    uses = [ael.Use(ref.component("ownerfile")) { purpose = "Writes session files owner-only and atomically." }]
    forbids = [
        ael.Forbid(ref.component("tui")) { reason = "The Store emits events the TUI translates into tea.Msg so the Elm update loop stays the only UI writer (store.go, architecture.md)." }
        ael.Forbid(ref.component("transport")) { reason = "capture is the shared model that transport, parsers and UI all depend on; depending back on transport would create a cycle." }
    ]
    preserves = [ref.invariant("store_publish_never_blocks"), ref.invariant("capture_retention_bounded")]
}

ael.Component("intercept") {
    title = "Intercept engine"
    statement = "Pause/edit/forward/drop handshake between per-connection goroutines and the UI, plus the registry of live injectable sessions."
    implements = [ref.interface("tamperer")]
    uses = [
        ael.Use(ref.component("capture")) { purpose = "Marks paused flows StatusPending and projects flows to scope targets." }
        ael.Use(ref.component("scope")) { purpose = "Decides which flows are in scope for pausing." }
    ]
    preserves = [ref.invariant("pause_blocks_only_its_connection")]
}

ael.Component("scope") {
    title = "Scope rules"
    statement = "Composable include/exclude match engine over host, path, method, protocol and body."
}

# --- Target process ---

ael.Component("runner") {
    title = "Target runner"
    statement = "Launches the target in a PTY with proxy and CA variables injected, optionally as another uid or via a login shell."
    uses = [ael.Use(ref.component("shellquote")) { purpose = "Quotes target arguments for -shell mode." }]
    preserves = [ref.invariant("credentials_scoped_to_child")]
}

ael.Component("terminal") {
    title = "Terminal emulator"
    statement = "VT emulator behind the Emulator interface that renders the target's PTY output for the left pane."
}

# --- Tooling over captured flows ---

ael.Component("replay") {
    title = "Replay"
    statement = "Resends a captured HTTP or gRPC flow to its origin."
    uses = [
        ael.Use(ref.component("capture")) { purpose = "Reads the source flow and builds the result flow." }
        ael.Use(ref.component("protocol")) { purpose = "Re-encodes edited request bodies (content-encoding, gRPC frames)." }
    ]
}

ael.Component("repeater") {
    title = "Repeater"
    statement = "Raw request templates, payload substitution and attack-mode job generation for fuzzing."
    uses = [
        ael.Use(ref.component("capture")) { purpose = "Builds templates from captured flows." }
        ael.Use(ref.component("protocol")) { purpose = "Re-encodes request bodies before sending." }
    ]
}

ael.Component("export") {
    title = "Export"
    statement = "Renders flows as curl commands, HAR 1.2 and plain text."
    uses = [
        ael.Use(ref.component("capture")) { purpose = "Reads flows to render." }
        ael.Use(ref.component("shellquote")) { purpose = "Quotes curl arguments." }
    ]
}

# --- UI ---

ael.Component("tui") {
    title = "Terminal UI"
    statement = "Bubbletea split-pane UI, flow list and detail views, editor, repeater view and keymaps."
    uses = [
        ael.Use(ref.component("capture")) { purpose = "Subscribes to Store events and renders flows." }
        ael.Use(ref.component("intercept")) { purpose = "Resolves pauses and injects frames into live sessions." }
        ael.Use(ref.component("protocol")) { purpose = "Uses WebSocket opcodes for frame injection." }
        ael.Use(ref.component("terminal")) { purpose = "Renders the left pane and forwards mouse/keys." }
        ael.Use(ref.component("runner")) { purpose = "Resizes and writes to the target PTY." }
        ael.Use(ref.component("replay")) { purpose = "Resends a selected flow." }
        ael.Use(ref.component("repeater")) { purpose = "Drives the repeater view." }
        ael.Use(ref.component("export")) { purpose = "Renders exports for the flow command and files." }
        ael.Use(ref.component("ownerfile")) { purpose = "Writes sessions and exports owner-only." }
        ael.Use(ref.component("theme")) { purpose = "Builds lipgloss styles from the theme." }
    ]
    forbids = [
        ael.Forbid(ref.component("transport")) { reason = "The UI must stay unaware of how a connection arrived and never mutate proxy internals; it only consumes Store events (architecture.md)." }
    ]
}

ael.Component("theme") {
    title = "Theme"
    statement = "Theme field and glyph definitions applied to the UI."
}

ael.Component("config") {
    title = "Config files"
    statement = "Locates and loads the user config directory and its legacy path."
}

# --- Leaf utilities ---

ael.Component("ownerfile") {
    title = "Owner-only atomic file writes"
    statement = "Writes capture data to a private temp inode, fsyncs, renames over the destination and fsyncs the parent directory."
    preserves = [ref.invariant("captured_secrets_written_owner_only")]
}

ael.Component("shellquote") {
    title = "Shell quoting"
    statement = "Single-quotes strings for POSIX shells."
}

# =============================================================================
# Interfaces
# =============================================================================

ael.Interface("protocol_plugin") {
    mechanism = "plugin"
    compatibility = "In-process only; a new protocol is a protocol.Protocol plus a Register call, with no proxy or UI change."
    title = "Protocol plugin"
    statement = "protocol.Protocol (Name, Detect, Handle) registered with protocol.Register and selected by protocol.Detect on the byte-level bridge."
}

ael.Interface("tamperer") {
    mechanism = "api"
    compatibility = "In-process only."
    title = "Tamperer hook"
    statement = "BeforeForward/BeforeDeliver return edited bytes or drop=true; ShouldIntercept* report without pausing so streaming transports can decide whether to buffer."
    preserves = [ref.invariant("pause_blocks_only_its_connection")]
}

ael.Interface("grpc_framing") {
    mechanism = "wire"
    compatibility = "gRPC length-prefixed message framing (1-byte compressed flag, 4-byte big-endian length); must round-trip byte-exact to peers."
    title = "gRPC framing"
    statement = "Encode/decode of gRPC message frames used for capture, tamper and replay."
}

ael.Interface("websocket_framing") {
    mechanism = "wire"
    compatibility = "RFC 6455 frames; masking must stay an involution and client frames must stay masked."
    title = "WebSocket framing"
    statement = "Parse and build WebSocket frames for capture and live frame injection."
}

ael.Interface("session_json") {
    mechanism = "format"
    compatibility = "Unversioned: the JSON encoding of []*capture.Flow. Renaming or retyping Flow/Message fields breaks loading older sessions via -load."
    title = "Session JSON"
    statement = "Reloadable capture session file written by capture.SaveFile and read by capture.LoadFile."
}

# =============================================================================
# Configuration
# =============================================================================

ael.Config(ref.component("cli"), "transparent_apply") {
    set_at = "boot"
    values = ["off", "on"]
    default = "off"
    title = "Transparent apply"
    statement = "-transparent-apply: install and tear down netfilter redirect rules as root; when off the rules are only logged."
}

ael.Config(ref.component("ownerfile"), "platform") {
    set_at = "compile"
    values = ["posix", "windows"]
    default = "posix"
    title = "Target platform"
    statement = "Build-tag split: POSIX gets 0600 mode, atomic rename and parent-dir fsync; Windows gets none of these."
}

# =============================================================================
# State
# =============================================================================

ael.State(ref.component("capture"), "flow_store") {
    form = "store"
    persistence = "memory"
    access = "shared_write"
    concurrency = "mutex"
    consistency = "Subscribers may miss incremental events; a full List() re-sync is authoritative."
    title = "Flow store"
    statement = "Insertion-ordered list of every captured *Flow. The proxy mutates flows in place through the pointer and then calls Touch."
}

ael.State(ref.component("intercept"), "pending_pauses") {
    form = "model"
    persistence = "memory"
    access = "owner_only"
    concurrency = "mutex"
    phases = ["active", "pending"]
    transitions = [
        ael.Transition {
            from = "active"
            to = "pending"
            via = [ref.component("intercept").operation("pause")]
            condition = "direction enabled and flow in scope"
        }
        ael.Transition {
            from = "pending"
            to = "active"
            via = [ref.component("intercept").operation("resolve")]
            condition = "last outstanding pause token for the flow is resolved"
        }
    ]
    title = "Pending pauses"
    statement = "Token-to-channel map and per-flow pause counts; a flow is StatusPending while any of its messages is paused."
    preserves = [ref.invariant("pause_blocks_only_its_connection")]
}

# =============================================================================
# Operations (primary boundary entry points only)
# =============================================================================

ael.Operation(ref.component("cli"), "execute_capture") {
    title = "Execute capture"
    statement = "Starts proxy, transparent listener/rules, target and terminal, runs the UI, then tears everything down exactly once in reverse order."
    calls = [
        ref.component("transparent").operation("apply_redirect")
        ref.component("runner").operation("start_target")
    ]
    post = [
        "Redirect rules installed by apply_redirect are flushed on every exit path, including target-not-found, UI error, SIGINT, SIGTERM, SIGHUP, SIGQUIT and a panic in a connection handler.",
        "Each teardown step runs exactly once.",
    ]
    preserves = [ref.invariant("redirect_rules_torn_down")]
}

ael.Operation(ref.component("transparent"), "apply_redirect") {
    title = "Apply redirect"
    statement = "As root, flushes stale rules and installs nft/iptables redirect rules for one uid to the proxy port; returns a teardown func."
    effects = ["io"]
    when = [ael.ConfigGate { config = ref.component("cli").config("transparent_apply"), any_of = ["on"] }]
    pre = ["Effective uid is 0.", "uid is a non-root uid distinct from the proxy's own uid, or proxy upstream traffic loops into the redirect."]
    post = ["On partial failure the already-applied rules are flushed before returning the error."]
    errors = {
        NotRoot = "Returned before any rule change when euid != 0."
        RuleFailed = "A rule command failed; partial rules are rolled back best-effort."
    }
    preserves = [ref.invariant("redirect_rules_torn_down")]
}

ael.Operation(ref.component("runner"), "start_target") {
    title = "Start target"
    statement = "Starts argv under a PTY with ProxyEnv-injected variables, optionally with resolved uid/gid/groups credentials applied to the child only and with CA descriptors inherited from fd 3."
    effects = ["io"]
    pre = ["env was built by ProxyEnv so HTTP(S)_PROXY and ALL_PROXY point at this run's proxy, trust-store-replacing CA variables point at the TrustBundle (CA plus system roots) and NODE_EXTRA_CA_CERTS at the CA alone."]
    post = ["Credentials are set on the child exec.Cmd only; the proxy process identity never changes."]
    errors = {ErrTargetNotFound = "argv[0] not on PATH; caller must still run teardown."}
    preserves = [ref.invariant("credentials_scoped_to_child")]
}

ael.Operation(ref.component("ca"), "load_or_create") {
    title = "Load or create CA"
    statement = "Narrows the data dir to 0700, loads ca.pem/ca.key, or generates a P-256 root and writes ca.pem 0644 and ca.key 0600."
    effects = ["io"]
    errors = {LoadFailed = "Any load/parse failure falls through to generating a new CA, which replaces the old files."}
}

ael.Operation(ref.component("ca"), "leaf_for") {
    title = "Leaf for host"
    statement = "Returns a cached or freshly signed leaf for an SNI host or IP literal, chained to the local CA."
    post = ["Leaf chain is [leaf, root]; DNS names go in DNSNames and IP literals in IPAddresses."]
}

ael.Operation(ref.component("proxy"), "intercept_tls") {
    title = "Intercept TLS"
    statement = "For hosts allowed by the MITM policy, terminates client TLS with a ca leaf and splits on ALPN into serveH2 or the byte-level bridge; other hosts are passed through blind."
    calls = [ref.component("ca").operation("leaf_for")]
    post = ["Hosts excluded by -no-mitm receive the original ClientHello unmodified."]
}

ael.Operation(ref.component("intercept"), "pause") {
    interface = ref.interface("tamperer")
    title = "Pause message"
    statement = "If the direction is enabled and the flow in scope, issues a fresh non-zero token, marks the flow pending, notifies the UI and blocks only the calling connection goroutine until resolved."
    reads = [ref.component("intercept").state("pending_pauses")]
    writes = [ref.component("intercept").state("pending_pauses")]
    effects = ["blocking"]
    post = [
        "Out-of-scope or disabled: returns immediately with the original bytes.",
        "The pending entry is removed even if the onPause callback panics.",
    ]
    preserves = [ref.invariant("pause_blocks_only_its_connection")]
}

ael.Operation(ref.component("intercept"), "resolve") {
    title = "Resolve pause"
    statement = "Claims a pause token under the lock and delivers the user's Forward/Drop decision to exactly that paused message."
    reads = [ref.component("intercept").state("pending_pauses")]
    writes = [ref.component("intercept").state("pending_pauses")]
    effects = {forbids = ["blocking"]}
    post = ["Unknown or already-resolved token returns false without blocking."]
    preserves = [ref.invariant("pause_blocks_only_its_connection")]
}

ael.Operation(ref.component("capture"), "publish") {
    title = "Publish store event"
    statement = "Add/Touch record a flow change and fan the event out to subscriber channels."
    writes = [ref.component("capture").state("flow_store")]
    effects = {forbids = ["blocking"]}
    post = ["A full subscriber buffer drops the event rather than stalling proxy traffic."]
    preserves = [ref.invariant("store_publish_never_blocks")]
}

ael.Operation(ref.component("capture"), "save_session") {
    interface = ref.interface("session_json")
    title = "Save session"
    statement = "Encodes flows as indented JSON through ownerfile.WriteFunc."
    calls = [ref.component("ownerfile").operation("write_atomic")]
    preserves = [ref.invariant("captured_secrets_written_owner_only")]
}

ael.Operation(ref.component("ownerfile"), "write_atomic") {
    title = "Write owner-only, atomically"
    statement = "Creates a temp file in the destination dir, chmods 0600, writes, fsyncs, closes, renames over path, then fsyncs the parent dir."
    effects = ["io"]
    post = [
        "POSIX: the destination is a new inode with mode 0600; a pre-existing symlink is replaced, not followed.",
        "A callback error leaves the destination unchanged and removes the temp file.",
    ]
    errors = {ParentSyncFailed = "Returned after the rename committed; the caller must not assume the new file is absent."}
    preserves = [ref.invariant("captured_secrets_written_owner_only")]
}

# =============================================================================
# Invariants and assumptions
# =============================================================================

ael.Invariant("captured_secrets_written_owner_only") {
    category = "security"
    title = "Captured secrets written owner-only"
    statement = "Sessions and exports (which hold credentials verbatim) are written with mode 0600 on a fresh inode, never by widening, reusing or following an existing file."
    scope = [ref.component("ownerfile"), ref.component("capture")]
    when = [ael.ConfigGate { config = ref.component("ownerfile").config("platform"), any_of = ["posix"] }]
    description = "Callers in tui and capture must go through ownerfile; os.WriteFile on a pre-existing path keeps its old mode."
}

ael.Invariant("wire_frames_round_trip"){
    category = "safety"
    title = "Wire frames round-trip byte-exact"
    statement = "Decoding then re-encoding gRPC and WebSocket frames preserves message order, compression flags, lengths and masking, so captured, tampered and replayed traffic stays valid on the wire."
    scope = [ref.component("protocol")]
}

ael.Invariant("pause_blocks_only_its_connection") {
    category = "liveness"
    title = "A pause blocks only its own connection"
    statement = "A paused message blocks only its per-connection goroutine; the UI never blocks on resolve, and each token releases exactly one paused message even with concurrent pauses on one flow."
    scope = [ref.component("intercept"), ref.interface("tamperer")]
}

ael.Invariant("store_publish_never_blocks") {
    category = "liveness"
    title = "Store publish never blocks traffic"
    statement = "Store event fan-out is non-blocking; a wedged subscriber loses incremental events instead of stalling proxy goroutines."
    scope = [ref.component("capture")]
}

ael.Invariant("listeners_loopback_only") {
    category = "security"
    title = "Listeners bind loopback only"
    statement = "The proxy and transparent listeners refuse non-loopback addresses, so captured traffic and the MITM CA are not exposed to the network."
    scope = [ref.component("proxy"), ref.component("transparent"), ref.component("cli")]
}

ael.Invariant("capture_retention_bounded") {
    category = "liveness"
    title = "Capture retention is bounded"
    statement = "The store caps retained flows, per-flow bodies, headers, metadata and streamed message bytes, evicting the oldest flows, so a long capture cannot exhaust memory."
    scope = [ref.component("capture")]
}

ael.Invariant("redirect_rules_torn_down") {
    category = "safety"
    title = "Redirect rules are torn down"
    statement = "Netfilter rules installed for a run are flushed on every exit path, so the target uid's traffic is not left redirected to a dead port."
    scope = [ref.component("cli"), ref.component("transparent")]
    when = [ael.ConfigGate { config = ref.component("cli").config("transparent_apply"), any_of = ["on"] }]
}

ael.Invariant("credentials_scoped_to_child") {
    category = "security"
    title = "Target credentials apply to the child only"
    statement = "-transparent-uid must be a non-root uid other than the proxy's, and its credentials are applied only to the target exec.Cmd."
    scope = [ref.component("runner")]
}

ael.Assumption("ca_key_private") {
    title = "CA key stays private"
    statement = "The data dir is narrowed to 0700 and ca.key is written 0600, so only the invoking user can mint leaves trusted by the child."
    if_broken = "Another local user could read ca.key and MITM any process that trusts this CA; no test covers these modes today."
}

# =============================================================================
# Decisions
# =============================================================================

ael.Decision("child_scoped_local_ca") {
    title = "Child-scoped local CA"
    statement = "Trust the local MITM CA only through variables injected into the child (SSL_CERT_FILE, CURL_CA_BUNDLE, REQUESTS_CA_BUNDLE, NODE_EXTRA_CA_CERTS, GIT_SSL_CAINFO). Variables that replace a client's trust store name ca-bundle.pem, the CA plus the roots the child would otherwise trust, so -no-mitm passthrough hosts still verify."
    rationale = "Nothing in the host's global trust store changes; pinned or OS-store-only clients are an accepted limit, mitigated by -no-mitm passthrough (architecture.md)."
    governs = [ref.component("ca"), ref.component("runner")]
    assumes = [ref.assumption("ca_key_private")]
    rejected_alternatives = {install_in_system_trust_store = "Would make every process on the host trust the local CA, not only the target."}
}

ael.Decision("transport_protocol_orthogonal") {
    title = "Transport and protocol parsing are orthogonal"
    statement = "Transport capture (proxy-env, transparent) and protocol parsing share only capture and the protocol/Tamperer interfaces."
    rationale = "A new protocol should need only a protocol.Protocol and a Register call, and the UI and parsers stay unaware of how a connection arrived (architecture.md)."
    governs = [ref.component("protocol"), ref.component("transport"), ref.component("tui")]
}

ael.Decision("shell_command_name_unquoted") {
    title = "-shell leaves a plain command name unquoted"
    statement = "In -shell mode, argv[0] stays bare when it matches a narrow safe charset; every argument is single-quoted."
    rationale = "In zsh, quoting any part of the command word disables alias expansion (architecture.md, runner.go)."
    governs = [ref.component("runner")]
    rejected_alternatives = {quote_command_name = "Silently breaks zsh aliases while functions still resolve."}
}

# =============================================================================
# Bindings
# =============================================================================

impl.Bind(ref.component("cli")) { owns = [impl.glob("cmd/cli-capture/**")] }
impl.Bind(ref.component("proxy")) { owns = [impl.glob("internal/proxy/*.go")] }
impl.Bind(ref.component("ca")) { owns = [impl.glob("internal/proxy/ca/**")] }
impl.Bind(ref.component("transparent")) { owns = [impl.glob("internal/transparent/**")] }
impl.Bind(ref.component("protocol")) { owns = [impl.glob("internal/protocol/**")] }
impl.Bind(ref.component("capture")) { owns = [impl.glob("internal/capture/**")] }
impl.Bind(ref.component("intercept")) { owns = [impl.glob("internal/intercept/**")] }
impl.Bind(ref.component("scope")) { owns = [impl.glob("internal/scope/**")] }
impl.Bind(ref.component("runner")) { owns = [impl.glob("internal/runner/**")] }
impl.Bind(ref.component("terminal")) { owns = [impl.glob("internal/terminal/**")] }
impl.Bind(ref.component("replay")) { owns = [impl.glob("internal/replay/**")] }
impl.Bind(ref.component("repeater")) { owns = [impl.glob("internal/repeater/**")] }
impl.Bind(ref.component("export")) { owns = [impl.glob("internal/export/**")] }
impl.Bind(ref.component("tui")) { owns = [impl.glob("internal/tui/**")] }
impl.Bind(ref.component("theme")) { owns = [impl.glob("internal/theme/**")] }
impl.Bind(ref.component("config")) { owns = [impl.glob("internal/config/**")] }
impl.Bind(ref.component("ownerfile")) { owns = [impl.glob("internal/ownerfile/**")] }
impl.Bind(ref.component("shellquote")) { owns = [impl.glob("internal/shellquote/**")] }

impl.Bind(ref.interface("protocol_plugin")) {
    code = [impl.symbol("Protocol", file="internal/protocol/protocol.go"), impl.symbol("Register"), impl.symbol("Detect")]
}
impl.Bind(ref.interface("tamperer")) { code = [impl.symbol("Tamperer")] }
impl.Bind(ref.interface("grpc_framing")) {
    code = [impl.symbol("EncodeGRPCFrames"), impl.symbol("DecodeGRPCFrames")]
}
impl.Bind(ref.invariant("wire_frames_round_trip")) {
    verified_by = [
        impl.symbol("TestGRPCFrameCodecPreservesOrderAndCompression")
        impl.symbol("TestGRPCFramerParsesAcrossReads")
        impl.symbol("TestFrameRoundTrip")
        impl.symbol("TestMaskIsInvolution")
    ]
}
impl.Bind(ref.interface("session_json")) {
    code = [impl.symbol("SaveFile"), impl.symbol("LoadFile")]
    verified_by = [impl.symbol("TestSessionRoundTrip")]
}

impl.Bind(ref.component("cli").operation("execute_capture")) { code = [impl.symbol("executeCapture")] }
impl.Bind(ref.component("transparent").operation("apply_redirect")) {
    code = [impl.symbol("ApplyRedirect", file="internal/transparent/apply_linux.go")]
}
impl.Bind(ref.component("runner").operation("start_target")) {
    code = [impl.symbol("ProxyEnv"), impl.symbol("TrustBundle"), impl.symbol("Start", file="internal/runner/runner.go"), impl.symbol("command", file="internal/runner/runner.go")]
    verified_by = [impl.symbol("TestProxyEnvSplitsReplacingAndExtendingTrust"), impl.symbol("TestTrustBundleKeepsTheUsersRoots")]
}
impl.Bind(ref.component("ca").operation("load_or_create")) { code = [impl.symbol("LoadOrCreate")] }
impl.Bind(ref.component("ca").operation("leaf_for")) {
    code = [impl.symbol("CA::LeafFor", file="internal/proxy/ca/ca.go")]
    verified_by = [impl.symbol("TestLeafChainsToCA"), impl.symbol("TestLeafCached")]
}
impl.Bind(ref.component("proxy").operation("intercept_tls")) {
    code = [impl.symbol("Proxy::interceptTLS", file="internal/proxy/proxy.go"), impl.symbol("Proxy::shouldMITM", file="internal/proxy/proxy.go")]
    verified_by = [impl.symbol("TestTransparentTLSPassthroughReceivesOriginalClientHello")]
}
impl.Bind(ref.component("intercept").operation("pause")) {
    code = [impl.symbol("Engine::pause", file="internal/intercept/intercept.go")]
}
impl.Bind(ref.component("intercept").operation("resolve")) {
    code = [impl.symbol("Engine::Resolve", file="internal/intercept/intercept.go")]
}
impl.Bind(ref.component("capture").operation("publish")) {
    code = [impl.symbol("Store::publish", file="internal/capture/store.go")]
}
impl.Bind(ref.component("capture").operation("save_session")) { code = [impl.symbol("SaveFile")] }
impl.Bind(ref.component("ownerfile").operation("write_atomic")) { code = [impl.symbol("WriteFunc")] }

impl.Bind(ref.invariant("captured_secrets_written_owner_only")) {
    verified_by = [
        impl.symbol("TestSaveFileNarrowsPreexistingSession")
        impl.symbol("TestWriteReplacesDestinationInode")
        impl.symbol("TestWriteFuncLeavesDestinationOnWriteError")
        impl.symbol("TestWriteReplacesSymlinkWithoutFollowingIt")
    ]
}
impl.Bind(ref.invariant("pause_blocks_only_its_connection")) {
    verified_by = [
        impl.symbol("TestInScopePausesUntilResolved")
        impl.symbol("TestConcurrentSameFlowPausesResolveByUniqueToken")
        impl.symbol("TestPauseTokenWrapSkipsOccupiedToken")
        impl.symbol("TestPauseCallbackPanicCleansItsPendingEntry")
    ]
}
impl.Bind(ref.invariant("redirect_rules_torn_down")) {
    verified_by = [
        impl.symbol("TestExecuteCaptureTargetNotFoundTearsDownRedirect")
        impl.symbol("TestExecuteCaptureProgramOutcomesCleanExactlyOnceInOrder")
        impl.symbol("TestExecuteCaptureSignalQuitsThenCleansExactlyOnce")
        impl.symbol("TestApplyTransparentRedirectCatchesHangupAndQuit")
        impl.symbol("TestRecoverConnectionContainsHandlerPanic")
    ]
}
impl.Bind(ref.invariant("credentials_scoped_to_child")) {
    verified_by = [
        impl.symbol("TestTransparentTargetCredentialsRejectsProxyUID")
        impl.symbol("TestTransparentTargetCredentialsRequiresUIDForApply")
        impl.symbol("TestConfigureUserCredentialsChangesOnlyChildCommand")
    ]
}
impl.Bind(ref.invariant("store_publish_never_blocks")) {
    verified_by = [impl.symbol("TestStoreSubscriberCoalescesLatestMetadataEvent")]
}
impl.Bind(ref.invariant("listeners_loopback_only")) {
    verified_by = [
        impl.symbol("TestListenRejectsNonLoopbackAddress", file="internal/proxy/proxy_boundary_test.go")
        impl.symbol("TestListenRejectsNonLoopbackAddress", file="internal/transparent/transparent_test.go")
        impl.symbol("TestValidateListenerAddressesRejectsExternalTransparentBind")
    ]
}
impl.Bind(ref.invariant("capture_retention_bounded")) {
    verified_by = [
        impl.symbol("TestStoreBoundsDirectFlowData")
        impl.symbol("TestStoreEvictsOldestFlowsAtRetentionLimit")
        impl.symbol("TestFlowAggregateRetentionCapsStreamingBytes")
        impl.symbol("TestStoreAggregateRetentionEvictsOldFlows")
    ]
}
impl.Bind(ref.decision("shell_command_name_unquoted")) { verified_by = [impl.symbol("TestShellCommand")] }
