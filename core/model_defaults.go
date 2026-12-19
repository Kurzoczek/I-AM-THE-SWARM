package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func canRelocate(m diskModel, c Config) bool {
	prev := c.Dirs.PreviousModels
	name := strings.ToLower(filepath.Base(m.Path))
	whisper := m.Kind == "file" && strings.HasPrefix(name, "ggml-") && strings.HasSuffix(name, ".bin") && !strings.Contains(name, "-of-")
	return prev != "" && filepath.IsAbs(prev) && len(m.parts) == 1 && (m.Kind == "gguf" || whisper) &&
		insideModelTree(prev, m.Path) && !insideModelTree(c.Dirs.Models, m.Path) &&
		filepath.Clean(c.Dirs.Models) == modelDefault(c)
}

func modelDefault(c Config) string {
	if c.Dirs.DefaultModels != "" {
		return filepath.Clean(c.Dirs.DefaultModels)
	}
	return filepath.Clean(c.Dirs.Models)
}

// Caller holds library.mu. Switching storage never migrates files.
func (a *App) selectModelDefault(path string, reset bool) error {
	if moveNow().Running {
		return fmt.Errorf("Trwa przenoszenie modeli")
	}
	a.ag.mu.Lock()
	busy := len(a.ag.active) > 0
	a.ag.mu.Unlock()
	if busy {
		return fmt.Errorf("Trwa operacja na modelach")
	}
	for _, d := range a.ag.dl.List() {
		if d.Status == "pobieranie" && d.Dir != "downloads" {
			return fmt.Errorf("Trwa pobieranie modelu")
		}
	}
	if reset {
		path = defaultModelsDir()
		if err := os.MkdirAll(path, 0700); err != nil {
			return err
		}
	}
	if err := a.cfg.setModelDefault(path, reset); err != nil {
		return err
	}
	a.library.found = nil
	a.ag.be.Rescan()
	return nil
}

func (c *Config) setModelDefault(path string, reset bool) error {
	next, err := validateModelScanDirectory(path)
	if err != nil {
		return err
	}
	if filepath.Dir(next) == next {
		return fmt.Errorf("Wybierz podfolder")
	}
	probe, err := os.CreateTemp(next, ".swarm-write-*")
	if err != nil {
		return err
	}
	closeErr := probe.Close()
	if err := os.Remove(probe.Name()); err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	old := c.Dirs
	if filepath.Clean(old.Models) != next {
		c.Dirs.PreviousModels = old.Models
	}
	c.Dirs.Models = next
	c.Dirs.DefaultModels = next
	if reset {
		c.Dirs.DefaultModels = ""
	}
	if err := c.saveLocked(); err != nil {
		c.Dirs = old
		return err
	}
	return nil
}
