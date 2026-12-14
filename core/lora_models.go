package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// These are hints, not a certificate that the adapter was trained on the same weights.
type modelMetadata struct {
	Name    string `json:"name,omitempty"`
	Arch    string `json:"arch,omitempty"`
	Layers  int    `json:"layers,omitempty"`
	Width   int    `json:"width,omitempty"`
	Adapter bool   `json:"adapter,omitempty"`
	Base    string `json:"base,omitempty"`
}

func (g ggufInfo) isAdapter() bool { return g.FileType == "adapter" || g.Adapter != "" }
func modelHeader(path string) (modelMetadata, error) {
	g, err := readGGUFFields(path, true)
	if err != nil {
		return modelMetadata{}, err
	}
	return g.metadata(), nil
}

func (g ggufInfo) metadata() modelMetadata {
	base := g.BaseName
	if strings.HasPrefix(g.BaseRepo, "https://huggingface.co/") {
		repo := strings.Split(strings.TrimPrefix(g.BaseRepo, "https://huggingface.co/"), "/")
		if len(repo) > 1 && repo[1] != "" {
			base = repo[1]
		}
	}
	return modelMetadata{g.Name, g.Arch, g.Layers, g.Embd, g.isAdapter(), base}
}

func adapterHeader(path string) (modelMetadata, error) {
	if !filepath.IsAbs(path) || strings.HasPrefix(path, `\\`) || !strings.EqualFold(filepath.Ext(path), ".gguf") {
		return modelMetadata{}, fmt.Errorf("Wybierz lokalną nakładkę GGUF")
	}
	if st, e := os.Lstat(path); e != nil || !st.Mode().IsRegular() {
		return modelMetadata{}, fmt.Errorf("Nie znaleziono pliku nakładki")
	}
	g, err := readGGUFFields(path, true)
	if err != nil || !g.isAdapter() || !strings.EqualFold(g.Adapter, "lora") {
		return modelMetadata{}, fmt.Errorf("Plik GGUF nie zawiera metadanych nakładki LoRA")
	}
	return g.metadata(), nil
}
func checkLoRAPair(base, adapter string) error {
	a, err := adapterHeader(adapter)
	if err != nil {
		return err
	}
	g, err := readGGUFCached(base)
	b := g.metadata()
	if err != nil {
		return err
	}
	if b.Adapter || (a.Arch != "" && b.Arch != "" && a.Arch != b.Arch) ||
		(a.Width > 0 && b.Width > 0 && a.Width != b.Width) || (a.Layers > 0 && b.Layers > 0 && a.Layers != b.Layers) {
		return fmt.Errorf("Niezgodna architektura lub wymiary nakładki i modelu")
	}
	return nil
}
func validateLoRA(c *Config, name, adapter string) error {
	for _, model := range scanModels(c.Dirs.Models) {
		if model.Name == name {
			return checkLoRAPair(model.path, adapter)
		}
	}
	for _, path := range c.LinkedModels {
		if m, e := diskModelAt(path, false); e == nil && m.Kind == "gguf" && m.Name == name {
			return checkLoRAPair(path, adapter)
		}
	}
	return fmt.Errorf("Wybierz dostępny model bazowy GGUF")
}

// Paths are returned only through the authenticated device-local library route.
func localGGUFs(ctx context.Context, c *Config) []diskModel {
	out := []diskModel{}
	add := func(path string) {
		if !strings.EqualFold(filepath.Ext(path), ".gguf") {
			return
		}
		m, err := diskModelAt(path, false)
		if err != nil {
			return
		}
		header, err := modelHeader(path)
		if err != nil {
			return
		}
		m.Meta = &header
		out = append(out, m)
	}
	for _, p := range c.LinkedModels {
		if ctx.Err() != nil {
			return out
		}
		add(p)
	}
	filepath.WalkDir(c.Dirs.Models, func(path string, d os.DirEntry, e error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if e == nil && d.Type().IsRegular() {
			add(path)
		}
		return nil
	})
	return out
}
