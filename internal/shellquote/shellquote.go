// Package shellquote makes strings safe to embed in a POSIX shell command line.
package shellquote

import "strings"

// Single wraps s in single quotes so a POSIX shell treats every byte literally.
// An embedded quote closes the run, escapes a literal one, and reopens.
func Single(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
