package content

import (
	"os"
	"strconv"
	"strings"
)

// inotify holds one watch per folder, and no descriptor per file.
func watchCost(int) int {
	return 1
}

// A quarter of the user's inotify watches, which every other program the user runs shares.
func defaultWatchBudget() int {
	data, err := os.ReadFile("/proc/sys/fs/inotify/max_user_watches")
	if err != nil {
		return 8192
	}
	limit, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || limit <= 0 {
		return 8192
	}
	return limit / 4
}
