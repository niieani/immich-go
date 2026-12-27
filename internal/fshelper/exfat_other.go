//go:build !darwin

package fshelper

import "time"

func exfatOffset(string) (time.Duration, bool) { return 0, false }
