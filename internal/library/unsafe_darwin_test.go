//go:build darwin

package library

import "testing"

func TestIsNonLocalFlags(t *testing.T) {
	if isNonLocalFlags(mntLocal) {
		t.Fatal("带 MNT_LOCAL 标志时不应判为非本地")
	}
	if !isNonLocalFlags(0) {
		t.Fatal("缺少 MNT_LOCAL 标志时应当判为非本地卷")
	}
	if UnsafeLocation(t.TempDir()) {
		t.Fatal("本机临时目录不应被判为不安全位置")
	}
}
