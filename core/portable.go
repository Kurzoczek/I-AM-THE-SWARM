package main

import (
	"os"
	"path/filepath"
)

// migrateAppDataIfNeeded – przy pierwszym starcie w nowej (przenośnej) lokalizacji kopiuje dane
// aplikacji z katalogu systemowego: config, stan, logi i pliki runtime. Modele, pobrane i wyniki
// ZOSTAJĄ na miejscu – ich ścieżki w config.json są bezwzględne, więc skopiowany config dalej na
// nie wskazuje. Zwraca true, jeśli cokolwiek skopiowano (do zalogowania po otwarciu dziennika).
func migrateAppDataIfNeeded(dataDir string) bool {
	old := osDataDir()
	if old == dataDir {
		return false // i tak używamy katalogu systemowego – nie ma skąd migrować
	}
	if _, err := os.Stat(filepath.Join(dataDir, "config.json")); err == nil {
		return false // nowa lokalizacja już ma dane – migracja odbyła się wcześniej
	}
	if _, err := os.Stat(filepath.Join(old, "config.json")); err != nil {
		return false // brak starych danych do przeniesienia
	}
	os.MkdirAll(dataDir, 0o755)
	done := false
	for _, name := range []string{
		"config.json", "config.json.bak",
		"state.json", "state.json.bak", "meta.json",
		"wymuszanie.json", "dziala.json", "procesy.json",
	} {
		if copyAppFile(filepath.Join(old, name), filepath.Join(dataDir, name)) {
			done = true
		}
	}
	if copyLogTree(filepath.Join(old, logDirName), filepath.Join(dataDir, logDirName)) {
		done = true
	}
	return done
}

// copyAppFile – kopiuje plik, jeśli źródło istnieje, a celu jeszcze nie ma. Zwraca true przy sukcesie.
func copyAppFile(src, dst string) bool {
	if _, err := os.Stat(src); err != nil {
		return false
	}
	if _, err := os.Stat(dst); err == nil {
		return false // nie nadpisuj istniejącego pliku
	}
	if err := copyFile(src, dst); err != nil {
		os.Remove(dst) // nie zostawiaj niepełnej kopii
		return false
	}
	return true
}

// copyLogTree – kopiuje katalog logów rekurencyjnie. Zwraca true, jeśli coś skopiowano.
func copyLogTree(src, dst string) bool {
	st, err := os.Stat(src)
	if err != nil || !st.IsDir() {
		return false
	}
	os.MkdirAll(dst, 0o755)
	ents, err := os.ReadDir(src)
	if err != nil {
		return false
	}
	any := false
	for _, e := range ents {
		s := filepath.Join(src, e.Name())
		d := filepath.Join(dst, e.Name())
		if e.IsDir() {
			if copyLogTree(s, d) {
				any = true
			}
		} else if copyAppFile(s, d) {
			any = true
		}
	}
	return any
}
