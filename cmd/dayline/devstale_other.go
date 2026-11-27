//go:build !unix

package main

// quitStaleDevInstance 只在 Unix 上结束遗留实例；其他平台没有 pgrep。
func quitStaleDevInstance() {}
