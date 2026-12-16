package protocol

import (
	"fmt"
	"log"
	"runtime/debug"
)

// Recover, when deferred directly, turns a panic in a connection goroutine
// into a logged error stored in err, which may be nil. A panic that escapes
// would end the process without teardown and leave transparent redirect
// rules installed.
func Recover(err *error) {
	if r := recover(); r != nil {
		log.Printf("connection panic: %v\n%s", r, debug.Stack())
		if err != nil {
			*err = fmt.Errorf("connection panic: %v", r)
		}
	}
}

// Guard runs `fn` and returns its error, or the panic as an error.
func Guard(fn func() error) (err error) {
	defer Recover(&err)
	return fn()
}
