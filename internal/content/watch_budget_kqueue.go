//go:build darwin || dragonfly || freebsd || netbsd || openbsd

package content

import "syscall"

// kqueue holds an open descriptor for a watched folder and for every entry in it.
func watchCost(entries int) int {
	return 1 + entries
}

// A quarter of the descriptors the process may open, leaving the rest for reading files, kernels and
// connections. Watching a whole home folder once took every one, and then nothing else could open.
func defaultWatchBudget() int {
	var limit syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &limit); err != nil || limit.Cur == 0 {
		return 1024
	}
	return int(min(limit.Cur, 1<<20) / 4)
}
