//go:build windows

package ownerfile

// Windows does not provide POSIX directory-fsync durability through a standard File handle.
func syncParent(string) error { return nil }
