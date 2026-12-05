package main

import "sync"

// Keeping the system awake while the swarm works ("work with the screen off").
// The screen may turn off; only system sleep is blocked. The lock is held by a helper
// (systemd-inhibit / caffeinate / SetThreadExecutionState) that ends together with the app,
// so nothing is left behind after a crash, and it can be switched on and off at run time.

var (
	awakeMu sync.Mutex
	awakeOn bool
)

func setKeepAwake(on bool) {
	awakeMu.Lock()
	defer awakeMu.Unlock()
	if on == awakeOn {
		return
	}
	var err error
	if on {
		err = startAwake()
	} else {
		stopAwake()
	}
	if err != nil {
		logf("Nie udało się zablokować usypiania systemu: %v", err)
		return
	}
	awakeOn = on
	if on {
		logf("Praca przy wyłączonym ekranie: system nie zaśnie, dopóki działa aplikacja")
	} else {
		logf("Praca przy wyłączonym ekranie wyłączona – system może zasypiać")
	}
}
