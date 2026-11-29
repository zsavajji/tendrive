package main

import (
	"strconv"
	"syscall"

	"github.com/rclone/rclone/fs"
)

// readMemMB reads RLIMIT_DATA, raises the soft limit to the hard one when it is lower, logs both, and
// returns the soft limit in MiB (0 for infinity or unreadable). The phone caps a headless engine at
// 30 MiB, or 128 MiB with the headless-mem addon (base-bb10, docs/09-headless-service.md).
func readMemMB() int {
	var r syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_DATA, &r); err != nil {
		fs.Logf(nil, "rlimit DATA: %v", err)
		return 0
	}
	// Linux's RLIM_INFINITY is -1, go-qnx's an unsigned 1<<64-3: this form compiles for both.
	infinity := uint64(syscall.RLIM_INFINITY & (1<<64 - 1))
	show := func(v uint64) string {
		if v == infinity {
			return "inf"
		}
		return strconv.FormatUint(v, 10)
	}
	soft, hard := show(uint64(r.Cur)), show(uint64(r.Max))
	raised := ""
	if uint64(r.Cur) != infinity && (uint64(r.Max) == infinity || r.Cur < r.Max) {
		up := syscall.Rlimit{Cur: r.Max, Max: r.Max}
		if err := syscall.Setrlimit(syscall.RLIMIT_DATA, &up); err != nil {
			fs.Logf(nil, "rlimit DATA: raise: %v", err)
		} else {
			r, raised = up, ", raised to the hard limit"
		}
	}
	fs.Logf(nil, "rlimit DATA: soft %s, hard %s%s", soft, hard, raised)
	if uint64(r.Cur) == infinity {
		return 0
	}
	return int(uint64(r.Cur) >> 20)
}

// goMemLimit is Go's soft memory limit for a cap of memMB: four fifths of it, so the collector works
// harder well before the OS kills us (30 MiB gives 24, 128 gives 102). 24 MiB when the cap is unknown.
func goMemLimit(memMB int) int64 {
	if memMB > 0 {
		return int64(memMB) << 20 / 5 * 4
	}
	return 24 << 20
}
