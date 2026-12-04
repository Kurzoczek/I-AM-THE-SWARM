//go:build !windows

package main

// osLocale – other systems report the language through environment variables (handled in systemLang).
func osLocale() string { return "" }
