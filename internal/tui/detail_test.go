package tui

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/citizen-123/cli-capture/internal/capture"
)

func TestRenderFlowDetailHTTP(t *testing.T) {
	f := capture.NewFlow("c", "api.example.com:443")
	f.Protocol = capture.ProtoHTTP1
	f.SNI = "api.example.com"
	f.Secure = true
	f.Status = capture.StatusComplete
	f.Request = &capture.Message{
		Direction: capture.ClientToServer,
		Summary:   "GET /v1/users HTTP/1.1",
		Headers:   http.Header{"Authorization": {"Bearer xyz"}},
		Body:      []byte("hello"),
		Meta:      map[string]string{"method": "GET", "path": "/v1/users"},
	}
	f.Response = &capture.Message{Direction: capture.ServerToClient, Summary: "200 OK", Body: []byte("world")}

	out := renderFlowDetail(f, 80, true)
	for _, want := range []string{"REQUEST", "RESPONSE", "Authorization: Bearer xyz", "hello", "world", "api.example.com"} {
		if !strings.Contains(out, want) {
			t.Errorf("detail missing %q:\n%s", want, out)
		}
	}
}

func TestBodyPreviewHexForBinary(t *testing.T) {
	binary := []byte{0x00, 0x01, 0x02, 0xff, 0xfe, 0x80}
	out := bodyPreview(binary, 80, true)
	if !strings.Contains(out, "00 01 02 ff fe 80") {
		t.Errorf("binary body should hex-dump: %q", out)
	}

	text := []byte("plain readable text")
	if got := bodyPreview(text, 80, true); got != "plain readable text" {
		t.Errorf("text body should render as-is, got %q", got)
	}
}

func TestBodyPreviewEmpty(t *testing.T) {
	if got := bodyPreview([]byte{}, 80, true); got != "" {
		t.Errorf("empty body should render as empty, got %q", got)
	}
	if got := bodyPreview(nil, 80, false); got != "" {
		t.Errorf("nil body should render as empty, got %q", got)
	}
}

func TestPrettyJSON(t *testing.T) {
	body := []byte(`{"name":"ada","age":36,"admin":true,"tags":["x","y"]}`)
	out, ok := prettyJSON(body, true)
	if !ok {
		t.Fatal("prettyJSON should detect a JSON object")
	}
	if !strings.Contains(out, "\n  ") {
		t.Errorf("output should be indented:\n%s", out)
	}
	for _, want := range []string{"name", "ada", "36", "true", "tags"} {
		if !strings.Contains(out, want) {
			t.Errorf("pretty JSON lost %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "expanded") {
		t.Errorf("plain JSON with no embedded strings should show no expansion marker:\n%s", out)
	}
}

func TestPrettyJSONRejectsNonJSON(t *testing.T) {
	if _, ok := prettyJSON([]byte("hello world"), true); ok {
		t.Error("plain text should not be treated as JSON")
	}
	if _, ok := prettyJSON([]byte(`{"bad": }`), true); ok {
		t.Error("invalid JSON should be rejected")
	}
	if _, ok := prettyJSON([]byte(`"just a string"`), true); ok {
		t.Error("a bare JSON string should not be prettified")
	}
}

func TestPrettyJSONTruncatedOrMalformed(t *testing.T) {
	// Captured traffic is frequently truncated mid-body or mid-string; this
	// must degrade to "not JSON" rather than panic.
	cases := [][]byte{
		[]byte(`{"a": `),
		[]byte(`{"a": "unterminated`),
		[]byte(`{"a": "esc\`),
		[]byte(`[1, 2,`),
		[]byte(`{`),
	}
	for _, body := range cases {
		if out, ok := prettyJSON(body, true); ok {
			t.Errorf("truncated body %q should not be treated as valid JSON, got %q", body, out)
		}
	}
}

func TestPrettyJSONExpandsEmbeddedJSONString(t *testing.T) {
	// Test the tool-call arguments format: a string value containing an escaped
	// JSON object.
	body := []byte(`{"input": "{\"command\":\"ls -la\",\"timeout\":30}"}`)
	out, ok := prettyJSON(body, true)
	if !ok {
		t.Fatal("prettyJSON should accept the outer object")
	}
	for _, want := range []string{"input", "command", "ls -la", "timeout", "30", "expanded"} {
		if !strings.Contains(out, want) {
			t.Errorf("expanded output missing %q:\n%s", want, out)
		}
	}
	// The literal escaped form must not remain, it should have been unwrapped.
	if strings.Contains(out, `\"command\"`) {
		t.Errorf("embedded JSON should be unwrapped, not left escaped:\n%s", out)
	}
}

func TestPrettyJSONExpandsDoublyNestedJSONString(t *testing.T) {
	// A payload containing an embedded JSON string that itself contains
	// another embedded JSON string (MCP-style nesting). Built with JSON
	// marshaling so the escaping is correct by construction rather than hand-typed.
	leaf := []byte(`{"leaf":true}`)
	leafStr, err := json.Marshal(string(leaf))
	if err != nil {
		t.Fatalf("marshal leaf: %v", err)
	}
	inner := []byte(`{"innerKey":` + string(leafStr) + `}`)
	innerStr, err := json.Marshal(string(inner))
	if err != nil {
		t.Fatalf("marshal inner: %v", err)
	}
	body := []byte(`{"outer":` + string(innerStr) + `}`)

	out, ok := prettyJSON(body, true)
	if !ok {
		t.Fatal("prettyJSON should accept the outer object")
	}
	for _, want := range []string{"outer", "innerKey", "leaf", "true"} {
		if !strings.Contains(out, want) {
			t.Errorf("doubly-nested expansion missing %q:\n%s", want, out)
		}
	}
	if n := strings.Count(out, "expanded"); n < 2 {
		t.Errorf("expected two expansion markers (one per nesting level), got %d:\n%s", n, out)
	}
}

func TestPrettyJSONExpandsEscapedNewlines(t *testing.T) {
	body := []byte(`{"text": "line one\nline two\nline three"}`)
	out, ok := prettyJSON(body, true)
	if !ok {
		t.Fatal("prettyJSON should accept the outer object")
	}
	for _, want := range []string{"line one", "line two", "line three", "expanded"} {
		if !strings.Contains(out, want) {
			t.Errorf("newline-expanded output missing %q:\n%s", want, out)
		}
	}
	// The escaped form ("line one\nline two" as one literal run) must be gone.
	if strings.Contains(out, `line one\nline two`) {
		t.Errorf("escaped newline should have been expanded, not left literal:\n%s", out)
	}
}

func TestExpandStringRendersTerminalControlsVisibly(t *testing.T) {
	// The JSON decoder turns the JSON escapes below into live terminal control
	// characters. Expanded text must render every control as a harmless visible
	// escape, including its untrusted line break.
	raw, err := json.Marshal("first line\nsecond \x1b[31mred\a\u009b1;2R")
	if err != nil {
		t.Fatalf("marshal expanded text: %v", err)
	}

	out, ok := expandString(string(raw), "", 0)
	if !ok {
		t.Fatal("escaped-newline text should expand")
	}
	for _, want := range []string{`first line\x0Asecond \x1B[31mred\x07\u009B1;2R`} {
		if !strings.Contains(out, want) {
			t.Errorf("expanded output missing safe text %q: %q", want, out)
		}
	}
	for _, control := range []string{"\x1b", "\a", "\u009b"} {
		if strings.Contains(out, control) {
			t.Errorf("expanded output emitted terminal control %q: %q", control, out)
		}
	}
}

func TestPrettyJSONExpandedEmbeddedJSONRendersTerminalControlsVisibly(t *testing.T) {
	inner, err := json.Marshal(map[string]string{
		"text": "first line\nsecond \x1b[31mred\a\u009b1;2R",
	})
	if err != nil {
		t.Fatalf("marshal embedded JSON: %v", err)
	}
	body, err := json.Marshal(map[string]string{"input": string(inner)})
	if err != nil {
		t.Fatalf("marshal outer JSON: %v", err)
	}

	out, ok := prettyJSON(body, true)
	if !ok {
		t.Fatal("outer JSON should render")
	}
	if !strings.Contains(out, "second \\x1B[31mred\\x07\\u009B1;2R") {
		t.Errorf("embedded JSON expansion did not render controls visibly: %q", out)
	}
	for _, control := range []string{"\x1b", "\a", "\u009b"} {
		if strings.Contains(out, control) {
			t.Errorf("embedded JSON expansion emitted terminal control %q: %q", control, out)
		}
	}
}

func TestPrettyJSONExpandedEmbeddedJSONRendersC1InKeyVisibly(t *testing.T) {
	inner := `{"key` + "\u009d" + `":"value"}`
	body, err := json.Marshal(map[string]string{"input": inner})
	if err != nil {
		t.Fatalf("marshal outer JSON: %v", err)
	}

	out, ok := prettyJSON(body, true)
	if !ok {
		t.Fatal("outer JSON should render")
	}
	if !strings.Contains(out, `"key\u009D"`) {
		t.Errorf("embedded JSON key did not render C1 visibly: %q", out)
	}
	if strings.Contains(out, "\u009d") {
		t.Errorf("embedded JSON key emitted a C1 control: %q", out)
	}
}

func TestPrettyJSONExpandedEmbeddedJSONRendersC1InSingleLineValueVisibly(t *testing.T) {
	inner := `{"key":"value` + "\u009b" + `1;2R"}`
	body, err := json.Marshal(map[string]string{"input": inner})
	if err != nil {
		t.Fatalf("marshal outer JSON: %v", err)
	}

	out, ok := prettyJSON(body, true)
	if !ok {
		t.Fatal("outer JSON should render")
	}
	if !strings.Contains(out, `"value\u009B1;2R"`) {
		t.Errorf("embedded JSON value did not render C1 visibly: %q", out)
	}
	if strings.Contains(out, "\u009b") {
		t.Errorf("embedded JSON value emitted a C1 control: %q", out)
	}
}

func TestPrettyJSONLeavesJSONShapedPrefixAlone(t *testing.T) {
	// A string starting with '{' that is not valid JSON must remain a plain
	// string because ordinary prose like "{not really json" is common.
	body := []byte(`{"note": "{not really json"}`)
	out, ok := prettyJSON(body, true)
	if !ok {
		t.Fatal("prettyJSON should accept the outer object")
	}
	if !strings.Contains(out, "{not really json") {
		t.Errorf("non-JSON string starting with '{' should render literally:\n%s", out)
	}
	if strings.Contains(out, "expanded") {
		t.Errorf("non-JSON string should not be marked as expanded:\n%s", out)
	}
}

func TestPrettyJSONExpandFalseLeavesLiteralEscapes(t *testing.T) {
	body := []byte(`{"input": "{\"command\":\"ls -la\"}"}`)
	out, ok := prettyJSON(body, false)
	if !ok {
		t.Fatal("prettyJSON should accept the outer object")
	}
	if strings.Contains(out, "expanded") {
		t.Errorf("expand=false must not expand embedded JSON:\n%s", out)
	}
	if !strings.Contains(out, `\"command\"`) {
		t.Errorf("expand=false should leave the escaped literal intact:\n%s", out)
	}
}

func TestColorizeJSONKeyVsStringValue(t *testing.T) {
	// A colon after a string marks it a key; distinguish key from value coloring
	// by structure (both render, we just verify content survives and it doesn't panic).
	out := colorizeJSON([]byte("{\n  \"k\": \"v\"\n}"), true, 0)
	if !strings.Contains(out, "k") || !strings.Contains(out, "v") {
		t.Errorf("colorize dropped content: %q", out)
	}
}

func TestBodyPreviewTruncates(t *testing.T) {
	body := bytes.Repeat([]byte("a"), 20000)
	out := bodyPreview(body, 80, true)
	if strings.Count(out, "a") >= len(body) || !strings.Contains(out, "11808 bytes omitted") ||
		!strings.Contains(out, "20000 bytes total") || !strings.Contains(out, "export") {
		t.Fatalf("preview must disclose its exact omission and full-content path: %q", out)
	}
}

func TestPrettyJSONLargeBodyWithManyEmbeddedStrings(t *testing.T) {
	// Confidence check that expansion over a large, deeply populated body
	// (many sibling embedded-JSON strings, not deep nesting) completes and
	// doesn't panic or corrupt content.
	type item struct {
		ID    int    `json:"id"`
		Input string `json:"input"`
	}
	items := make([]item, 500)
	for i := range items {
		args, err := json.Marshal(map[string]any{"command": "ls -la", "n": i})
		if err != nil {
			t.Fatalf("marshal args: %v", err)
		}
		items[i] = item{ID: i, Input: string(args)}
	}
	body, err := json.Marshal(items)
	if err != nil {
		t.Fatalf("marshal items: %v", err)
	}

	out, ok := prettyJSON(body, true)
	if !ok {
		t.Fatal("prettyJSON should accept a large valid array")
	}
	for _, want := range []string{"command", "ls -la", "expanded"} {
		if !strings.Contains(out, want) {
			t.Errorf("large body expansion missing %q", want)
		}
	}
}

func TestSanitizeCaptureTextEscapesEveryC0AndC1Control(t *testing.T) {
	var input strings.Builder
	for r := rune(0); r <= 0x1f; r++ {
		input.WriteRune(r)
	}
	input.WriteRune(0x7f)
	for r := rune(0x80); r <= 0x9f; r++ {
		input.WriteRune(r)
	}

	got := sanitizeCaptureText(input.String())
	for _, r := range got {
		if r <= 0x1f || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
			t.Fatalf("sanitized text retained control %U in %q", r, got)
		}
	}
	for _, want := range []string{`\x00`, `\x1F`, `\x7F`, `\u0080`, `\u009F`} {
		if !strings.Contains(got, want) {
			t.Errorf("sanitized text missing %q: %q", want, got)
		}
	}
}

func TestDetailResponseStatusSeparateFromLifecycle(t *testing.T) {
	for _, status := range []string{"404 Not Found", "500 Internal Server Error"} {
		f := flowWithResp(status, 0)
		f.Status = capture.StatusComplete
		f.Err = errors.New("upstream closed after response")
		out := ansi.Strip(renderFlowDetail(f, 80, true))
		for _, want := range []string{"HTTP response: " + status, "lifecycle done", f.Err.Error()} {
			if !strings.Contains(out, want) {
				t.Fatalf("missing %q in detail: %s", want, out)
			}
		}
		f.Response.Meta = nil
		f.Response.Summary = "HTTP/1.1 " + status
		if out := ansi.Strip(renderFlowDetail(f, 80, true)); !strings.Contains(out, "HTTP response: "+status) {
			t.Fatalf("summary-only capture lost response status: %s", out)
		}
	}
}

func TestCaptureEditorSeedEscapesControlsAndKeepsLines(t *testing.T) {
	unsafe := "\x1b]8;;https://attacker.example\x07"
	m := Model{
		ta:        newEditor(),
		paused:    &capture.Flow{Protocol: capture.ProtoHTTP1},
		pausedMsg: &capture.Message{Raw: []byte("GET / HTTP/1.1\r\nX-Test: " + unsafe + "\r\n\r\nbody")},
	}
	m.enterEdit()
	if got := m.ta.Value(); strings.ContainsAny(got, "\x1b\x07") {
		t.Fatalf("editor seed emitted a terminal control byte: %q", got)
	}
	if got := m.ta.Value(); !strings.Contains(got, "X-Test: ]8;;https://attacker.example") {
		t.Errorf("editor seed lost the header's printable text: %q", got)
	}
	if got := m.ta.Value(); got != strings.ReplaceAll(got, "\r", "") {
		t.Errorf("editor seed retained carriage return: %q", got)
	}
	if got := m.ta.Value(); !strings.Contains(got, "\nX-Test:") {
		t.Errorf("editor seed lost request line boundaries: %q", got)
	}
}

func TestRenderFlowDetailEscapesCapturedTerminalControls(t *testing.T) {
	osc := "\x1b]8;;https://attacker.example\x07"
	c1 := "\u009b1;2R"
	f := capture.NewFlow("client", "server"+osc)
	f.Protocol = capture.Protocol("http" + c1)
	f.SNI = "sni" + osc
	f.Err = errors.New("error" + c1)
	f.Request = &capture.Message{
		Direction: capture.ClientToServer,
		Summary:   "GET " + osc,
		Headers:   map[string][]string{"X" + c1: {"value" + osc}},
		Meta:      map[string]string{"meta" + osc: "value" + c1},
		Body:      []byte(strings.Repeat("text ", 24) + "\n" + osc + c1),
	}
	f.Response = &capture.Message{Summary: "response" + c1}
	f.Messages = []*capture.Message{{Direction: capture.ServerToClient, Summary: "stream" + osc, Body: []byte("body" + c1)}}

	out := renderFlowDetail(f, 80, true)
	for _, unsafe := range []string{osc, c1} {
		if strings.Contains(out, unsafe) {
			t.Errorf("detail emitted untrusted terminal sequence %q: %q", unsafe, out)
		}
	}
	for _, safe := range []string{`\x1B]8;;https://attacker.example\x07`, `\u009B1;2R`} {
		if !strings.Contains(out, safe) {
			t.Errorf("detail missing escaped capture text %q: %q", safe, out)
		}
	}
}
func TestDetailStreamingDirectionAndProvenance(t *testing.T) {
	f := capture.NewFlow("client", "server")
	f.Protocol = capture.ProtoWebSocket
	f.Messages = []*capture.Message{
		{Direction: capture.ClientToServer, Summary: "→ ws:text 4 B", Body: []byte("sent"), Meta: map[string]string{"injected": "true"}},
		{Direction: capture.ServerToClient, Summary: "← ws:text 4 B", Body: []byte("echo")},
	}
	out := ansi.Strip(renderFlowDetail(f, 80, true))
	if strings.Count(out, "→") != 1 || strings.Count(out, "←") != 1 || strings.Count(out, "[injected]") != 1 {
		t.Fatalf("streaming identity duplicated or omitted: %s", out)
	}
	if !strings.Contains(out, "sent") || !strings.Contains(out, "echo") {
		t.Fatalf("streaming payloads missing: %s", out)
	}
}

func TestDetailRawExpandedSwitchPreservesCapture(t *testing.T) {
	f := flowWithResp("200 OK", 0)
	f.Response.Body = []byte(`{"nested":"{\"value\":42}","lines":"a\nb"}`)
	f.Response.Raw = append([]byte("HTTP/1.1 200 OK\r\nX-Control: \x1b[2J\r\n\r\n"), f.Response.Body...)
	body, raw := bytes.Clone(f.Response.Body), bytes.Clone(f.Response.Raw)
	expanded := ansi.Strip(wrapDetail(f, 100, true))
	literal := ansi.Strip(wrapDetail(f, 100, false))
	if !strings.Contains(expanded, "expanded JSON") || strings.Contains(literal, "expanded JSON") {
		t.Fatalf("mode did not change JSON representation:\nexpanded=%s\nraw=%s", expanded, literal)
	}
	if !strings.Contains(literal, "Captured serialized HTTP/1.1") ||
		!strings.Contains(literal, `\x1B[2J`) || !strings.Contains(literal, string(body)) {
		t.Fatalf("raw mode lost serialized data or safe controls: %s", literal)
	}
	if again := ansi.Strip(wrapDetail(f, 100, true)); again != expanded ||
		!bytes.Equal(body, f.Response.Body) || !bytes.Equal(raw, f.Response.Raw) {
		t.Fatal("switching representations mutated captured bytes or expanded output")
	}
	f.Response.Raw = nil
	if fallback := ansi.Strip(renderFlowDetail(f, 100, false)); !strings.Contains(fallback, "Captured body fallback") || !strings.Contains(fallback, string(body)) {
		t.Fatalf("missing explicitly labeled captured-body fallback: %s", fallback)
	}
}

func TestDetailBinaryRowsFitNarrowWidths(t *testing.T) {
	body := bytes.Repeat([]byte{0, 1, 0x80, 0xff}, 20)
	for _, width := range []int{12, 17, 24, 36, 80} {
		out := bodyPreview(body, width, true)
		for _, row := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
			if ansi.StringWidth(row) > width {
				t.Fatalf("hex row overflows %d cells: %q", width, row)
			}
			if strings.Contains(row, "|") && strings.Count(row, "|") != 2 {
				t.Fatalf("ASCII column split from hex bytes: %q", row)
			}
		}
	}
}

func TestDetailMessageLimitDisclosesOmittedCount(t *testing.T) {
	f := capture.NewFlow("client", "server")
	f.Protocol = capture.ProtoWebSocket
	for range 302 {
		f.Messages = append(f.Messages, &capture.Message{Summary: "ws:text", Body: []byte("payload")})
	}
	out := ansi.Strip(renderFlowDetail(f, 80, true))
	if strings.Count(out, "payload") != 300 || !strings.Contains(out, "2 messages omitted (302 total)") || !strings.Contains(out, "export") {
		t.Fatal("message preview did not bound content and disclose the full-content path")
	}
}
