//go:build !darwin

package library

func isRemoteMount(string) bool { return false }
