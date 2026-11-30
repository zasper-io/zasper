//go:build !linux && !darwin && !dragonfly && !freebsd && !netbsd && !openbsd

package content

// Windows holds one handle per folder.
func watchCost(int) int {
	return 1
}

func defaultWatchBudget() int {
	return 1 << 16
}
