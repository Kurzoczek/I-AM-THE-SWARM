//go:build linux

package main

import (
	"os"
	"os/user"
	"strconv"
	"syscall"
)

// fileOwner – nazwa użytkownika, który utworzył plik (prośba o instalację z panelu).
func fileOwner(p string) string {
	st, err := os.Stat(p)
	if err != nil {
		return ""
	}
	s, ok := st.Sys().(*syscall.Stat_t)
	if !ok || s.Uid == 0 {
		return ""
	}
	u, err := user.LookupId(strconv.Itoa(int(s.Uid)))
	if err != nil {
		return ""
	}
	return u.Username
}

// userIsAdmin – czy użytkownik i tak może zostać rootem (grupa sudo, wheel albo admin).
func userIsAdmin(name string) bool {
	u, err := user.Lookup(name)
	if err != nil {
		return false
	}
	gids, err := u.GroupIds()
	if err != nil {
		return false
	}
	for _, g := range gids {
		if gr, err := user.LookupGroupId(g); err == nil {
			switch gr.Name {
			case "sudo", "wheel", "admin":
				return true
			}
		}
	}
	return false
}
