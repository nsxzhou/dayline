//go:build darwin

package library

import (
	"os"
	"path/filepath"
	"syscall"
)

// mntLocal 是 Darwin sys/mount.h 中的 MNT_LOCAL 标志。
const mntLocal = 0x1000

func isRemoteMount(dir string) bool {
	p := existingAncestor(dir)
	if p == "" {
		return false
	}
	var st syscall.Statfs_t
	if err := syscall.Statfs(p, &st); err != nil {
		return false
	}
	return isNonLocalFlags(st.Flags)
}

func isNonLocalFlags(flags uint32) bool {
	return flags&mntLocal == 0
}

func existingAncestor(dir string) string {
	cur := filepath.Clean(dir)
	for cur != "" {
		if _, err := os.Stat(cur); err == nil {
			return cur
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}
	return ""
}
