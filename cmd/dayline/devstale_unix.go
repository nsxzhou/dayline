//go:build unix

package main

import (
	"os"
	"os/exec"
	"regexp"
	"syscall"
	"time"
)

// quitStaleDevInstance 结束上一次遗留的开发实例，只在 mygo dev 启动的构建里生效。
//
// 直接关掉终端只会结束 mygo dev，Dayline Dev 会留下来占着单实例锁；
// 新构建再启动时只能把命令行转交给它然后自己退出，看起来像“启动不了”。
// 这里先请旧实例退出（SIGTERM 走正常退出流程，草稿会落盘），
// 等锁释放后再交给 RequestSingleInstanceLock。只结束可执行文件路径完全相同的
// 进程，不会碰到正式版 Dayline。
func quitStaleDevInstance() {
	// mygo 在包初始化时就清掉了 MYGO_DEV（免得被子进程继承），
	// 所以用 mygo dev 同时设置的 MYGO_ENV 判断。
	if os.Getenv("MYGO_ENV") != "development" {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	out, err := exec.Command("pgrep", "-f", "^"+regexp.QuoteMeta(exe)).Output()
	if err != nil {
		return // pgrep 无匹配时以 1 退出：没有旧实例
	}
	pids := otherPIDs(string(out), os.Getpid())
	if len(pids) == 0 {
		return
	}
	for _, pid := range pids {
		_ = syscall.Kill(pid, syscall.SIGTERM)
	}
	// 等旧实例退出、释放锁，别在这中间把命令行转交给它。
	if waitGone(pids, 5*time.Second) {
		return
	}
	for _, pid := range pids {
		_ = syscall.Kill(pid, syscall.SIGKILL)
	}
	waitGone(pids, time.Second)
}

// waitGone 等到 pids 全部退出，返回是否在 d 内完成。
func waitGone(pids []int, d time.Duration) bool {
	deadline := time.Now().Add(d)
	for len(pids) > 0 {
		alive := pids[:0]
		for _, pid := range pids {
			if syscall.Kill(pid, 0) == nil {
				alive = append(alive, pid)
			}
		}
		pids = alive
		if len(pids) == 0 {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(50 * time.Millisecond)
	}
	return true
}
