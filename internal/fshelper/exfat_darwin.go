package fshelper

import (
	"syscall"
	"time"
)

// Snapshot the local offset once per scan. macOS interprets camera exFAT
// timestamps without a valid UTC offset using the current offset.
func exfatOffset(root string) (time.Duration, bool) {
	var stat syscall.Statfs_t
	if syscall.Statfs(root, &stat) != nil || stat.Fstypename != [16]int8{'e', 'x', 'f', 'a', 't'} {
		return 0, false
	}
	_, seconds := time.Now().Zone()
	return time.Duration(seconds) * time.Second, true
}
