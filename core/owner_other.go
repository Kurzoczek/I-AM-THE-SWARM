//go:build !linux

package main

func fileOwner(string) string { return "" }
func userIsAdmin(string) bool { return false }
