package main

import (
	"strconv"
	"strings"
)

// otherPIDs 解析 pgrep 的输出，返回除 self 以外的进程号。
func otherPIDs(out string, self int) []int {
	var pids []int
	for _, field := range strings.Fields(out) {
		pid, err := strconv.Atoi(field)
		if err == nil && pid > 0 && pid != self {
			pids = append(pids, pid)
		}
	}
	return pids
}
