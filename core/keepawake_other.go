//go:build !linux && !darwin && !windows

package main

func startAwake() error { return nil }
func stopAwake()        {}
