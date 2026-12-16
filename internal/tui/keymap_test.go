package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestZeroKeyMapFallsBackToDefaults(t *testing.T) {
	// A zero-value Model (used throughout the tests) must still dispatch.
	if got := (KeyMap{}).Action(ctxTraffic, "j"); got != ActFlowNext {
		t.Errorf("zero KeyMap Action = %q, want %q", got, ActFlowNext)
	}
}

func TestOverridesRebindAndUnbind(t *testing.T) {
	km, err := NewKeyMap("ctrl+b", map[string]map[string]string{
		ctxTraffic: {
			"g":   string(ActFlowPrev), // add
			"j":   string(Unbind),      // remove a default
			"tab": string(ActDetailOpen),
		},
	})
	if err != nil {
		t.Fatalf("NewKeyMap: %v", err)
	}
	if got := km.Action(ctxTraffic, "g"); got != ActFlowPrev {
		t.Errorf("g = %q, want %q", got, ActFlowPrev)
	}
	if got := km.Action(ctxTraffic, "j"); got != "" {
		t.Errorf("j should be unbound, got %q", got)
	}
	// Unbinding one key of an action leaves its other keys alone.
	if got := km.Action(ctxTraffic, "down"); got != ActFlowNext {
		t.Errorf("down = %q, want %q", got, ActFlowNext)
	}
	if km.Leader != tea.KeyCtrlB || km.LeaderName != "ctrl+b" {
		t.Errorf("leader = %v/%q, want ctrl+b", km.Leader, km.LeaderName)
	}
}

// Ctrl+Space is a common leader when a target app claims the ctrl letters.
// Terminals send NUL for it, which bubbletea calls "ctrl+@," so the configured
// leader string must resolve to that key type.
func TestNewKeyMapAcceptsCtrlSpace(t *testing.T) {
	km, err := NewKeyMap("ctrl+space", nil)
	if err != nil {
		t.Fatalf("NewKeyMap(\"ctrl+space\", nil) = %v, want no error", err)
	}
	if km.Leader != tea.KeyCtrlAt {
		t.Errorf("leader key type = %v, want %v (NUL)", km.Leader, tea.KeyCtrlAt)
	}
	if km.LeaderName != "ctrl+space" {
		t.Errorf("leader name = %q, want %q — the name is what the help overlay shows", km.LeaderName, "ctrl+space")
	}
	out := strings.ToLower((Model{}).WithKeys(km).helpView())
	if !strings.Contains(out, "ctrl+space") || strings.Contains(out, "ctrl+@") {
		t.Errorf("help should preserve configured leader spelling ctrl+space; got:\n%s", out)
	}
}

func TestNewKeyMapRejectsBindingsShadowedByLeaderRuntimeKey(t *testing.T) {
	contextActions := map[string]Action{
		ctxLeader:   ActPaneSwitch,
		ctxTraffic:  ActFlowNext,
		ctxDetail:   ActDetailClose,
		ctxEditor:   ActEditorCancel,
		ctxRepeater: ActRepeaterClose,
	}
	for _, leader := range []string{"ctrl+space", "ctrl+@"} {
		for _, key := range []string{"ctrl+space", "ctrl+@"} {
			for ctx := range contextActions {
				name := leader + "/" + key + "/" + ctx
				t.Run(name, func(t *testing.T) {
					_, err := NewKeyMap(leader, map[string]map[string]string{
						ctx: {key: string(contextActions[ctx])},
					})
					if err == nil {
						t.Fatalf("NewKeyMap(%q, binding %q in %s) succeeded, want an error", leader, key, ctx)
					}
					for _, want := range []string{
						"keys: " + ctx,
						"key \"" + key + "\"",
						"leader \"" + leader + "\"",
					} {
						if !strings.Contains(err.Error(), want) {
							t.Errorf("error %q should mention %q", err, want)
						}
					}
				})
			}
		}
	}
}

func TestNewKeyMapAllowsBindingWithDifferentControlKeyType(t *testing.T) {
	km, err := NewKeyMap("ctrl+a", map[string]map[string]string{
		ctxLeader:  {"ctrl+b": string(ActPaneSwitch)},
		ctxTraffic: {"ctrl+b": string(ActFlowNext)},
	})
	if err != nil {
		t.Fatalf("NewKeyMap with leader ctrl+a and binding ctrl+b: %v", err)
	}
	if got := km.Action(ctxLeader, "ctrl+b"); got != ActPaneSwitch {
		t.Errorf("leader ctrl+b binding = %q, want %q", got, ActPaneSwitch)
	}
	if got := km.Action(ctxTraffic, "ctrl+b"); got != ActFlowNext {
		t.Errorf("traffic ctrl+b binding = %q, want %q", got, ActFlowNext)
	}
}

func TestNewKeyMapAllowsAltLeaderBinding(t *testing.T) {
	km, err := NewKeyMap("ctrl+a", map[string]map[string]string{
		ctxLeader:  {"alt+ctrl+a": string(ActPaneSwitch)},
		ctxTraffic: {"alt+ctrl+a": string(ActFlowNext)},
	})
	if err != nil {
		t.Fatalf("NewKeyMap with alt+ctrl+a bindings: %v", err)
	}
	if got := km.Action(ctxLeader, "alt+ctrl+a"); got != ActPaneSwitch {
		t.Errorf("leader alt+ctrl+a binding = %q, want %q", got, ActPaneSwitch)
	}
	if got := km.Action(ctxTraffic, "alt+ctrl+a"); got != ActFlowNext {
		t.Errorf("traffic alt+ctrl+a binding = %q, want %q", got, ActFlowNext)
	}
}

func TestNewKeyMapRejectsBadConfig(t *testing.T) {
	cases := []struct {
		name      string
		leader    string
		overrides map[string]map[string]string
		wantIn    string
	}{
		{"unknown context", "", map[string]map[string]string{"trafic": {"j": "flow.next"}}, "unknown context"},
		{"unknown action", "", map[string]map[string]string{ctxTraffic: {"j": "flow.nxt"}}, "not available in this context"},
		// A real action, but in a context whose dispatch never handles it: the
		// traffic pane has no session.save, so binding it there can't fire.
		{"action wrong context", "", map[string]map[string]string{ctxTraffic: {"z": "session.save"}}, "not available in this context"},
		{"leader not a ctrl key", "x", nil, "must be a ctrl key"},
		{"leader is tab", "tab", nil, "must be a ctrl key"},
		// Binding the leader inside another context can never fire, because the
		// leader is consumed before the context is consulted.
		{"shadowed by leader", "ctrl+a", map[string]map[string]string{ctxTraffic: {"ctrl+a": "flow.next"}}, "never reaches"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := NewKeyMap(c.leader, c.overrides)
			if err == nil {
				t.Fatalf("NewKeyMap(%q, %v) succeeded, want an error", c.leader, c.overrides)
			}
			if !strings.Contains(err.Error(), c.wantIn) {
				t.Errorf("error %q should mention %q", err, c.wantIn)
			}
		})
	}
}

func TestEveryDefaultActionIsAKnownAction(t *testing.T) {
	known := map[string]bool{}
	for _, a := range knownActions() {
		known[a] = true
	}
	for ctx, binds := range defaults {
		for _, b := range binds {
			if !known[string(b.action)] {
				t.Errorf("%s: action %q is not in knownActions()", ctx, b.action)
			}
		}
	}
	// Each advertised action must be bindable in the context that dispatches it
	// (validation is per context, so it's only accepted where it can run).
	for ctx, binds := range defaults {
		for _, b := range binds {
			if _, err := NewKeyMap("", map[string]map[string]string{ctx: {"Q": string(b.action)}}); err != nil {
				t.Errorf("%s: advertised action %q rejected in its own context: %v", ctx, b.action, err)
			}
		}
	}
}

func TestHelpFollowsTheKeymap(t *testing.T) {
	km, err := NewKeyMap("ctrl+b", map[string]map[string]string{
		ctxTraffic: {
			"g": string(ActFlowPrev),
			"k": string(Unbind),
			"x": string(Unbind), // the only key for resend
		},
	})
	if err != nil {
		t.Fatalf("NewKeyMap: %v", err)
	}
	out := (Model{}).WithKeys(km).helpView()

	if !strings.Contains(out, "Ctrl+B") {
		t.Error("help should name the configured leader")
	}
	if strings.Contains(out, "Ctrl+Space") {
		t.Error("help should not mention the default leader once it is rebound")
	}
	if !strings.Contains(out, "g") {
		t.Error("help should list a newly bound key")
	}
	// An action with no keys left drops out of the key sections entirely. Only
	// those sections are keymap-derived: ':resend' stays listed below, because
	// the command line is reachable whether or not the action still has a key.
	keyHelp, _, _ := strings.Cut(out, vimHelpHeading)
	if strings.Contains(keyHelp, "resend the selected flow") {
		t.Error("fully unbound action should not appear in help")
	}
	// The space key needs a readable name or the row looks blank.
	if !strings.Contains(out, "space") {
		t.Error("help should render the space binding as \"space\"")
	}
}

func TestHelpCoversEveryBoundAction(t *testing.T) {
	// The old help was a second hand-written list and had drifted from the
	// dispatch. This test checks that the two agree.
	out := (Model{}).helpView()
	for ctx, binds := range defaults {
		for _, b := range binds {
			if !strings.Contains(out, b.desc) {
				t.Errorf("%s: help is missing %q (%s)", ctx, b.desc, b.action)
			}
		}
	}
}

func TestKeysForIsStable(t *testing.T) {
	km := DefaultKeyMap()
	for range 20 {
		if got := km.keysFor(ctxTraffic, ActFlowPrev); len(got) != 2 || got[0] != "k" || got[1] != "up" {
			t.Fatalf("keysFor = %v, want [k up] every time", got)
		}
	}
}

func TestCtrlSpaceIsAcceptedAsTheLeader(t *testing.T) {
	// Terminals send NUL for Ctrl+Space. Bubble Tea calls that key ctrl+@, and
	// both spellings must resolve to it. LeaderName keeps the user's spelling.
	for _, leader := range []string{"ctrl+space", "ctrl+@"} {
		t.Run(leader, func(t *testing.T) {
			km, err := NewKeyMap(leader, nil)
			if err != nil {
				t.Fatalf("NewKeyMap(%q): %v", leader, err)
			}
			if km.Leader != tea.KeyNull {
				t.Errorf("leader = %v, want NUL", km.Leader)
			}
			if km.LeaderName != leader {
				t.Errorf("leader name = %q, want %q", km.LeaderName, leader)
			}
			// NUL is the zero key type, so the keymap must still differ from the
			// zero value that falls back to defaults.
			if got := km.Action(ctxTraffic, "j"); got != ActFlowNext {
				t.Errorf("Action(traffic, j) = %q, want %q", got, ActFlowNext)
			}
			if out := (Model{}).WithKeys(km).helpView(); !strings.Contains(out, "Ctrl+Space") {
				t.Error("help should name the leader as Ctrl+Space")
			}
		})
	}
}

// The rejection message lists the accepted leaders by hand, so it can drift
// from controlKeyType. Every accepted spelling outside the stated
// "ctrl+a … ctrl+z" range must appear in it by name.
func TestLeaderErrorNamesEveryAcceptedSpelling(t *testing.T) {
	_, err := NewKeyMap("definitely-not-a-key", nil)
	if err == nil {
		t.Fatal("NewKeyMap with a junk leader should fail")
	}
	names := []string{"ctrl+space"}
	for i := 0; i <= 26; i++ {
		names = append(names, tea.KeyType(i).String())
	}
	for _, name := range names {
		if _, ok := controlKeyType(name); !ok {
			continue
		}
		if len(name) == len("ctrl+a") && name[5] >= 'a' && name[5] <= 'z' {
			continue
		}
		if !strings.Contains(err.Error(), name) {
			t.Errorf("rejection message should name the accepted leader %q: %v", name, err)
		}
	}
}
