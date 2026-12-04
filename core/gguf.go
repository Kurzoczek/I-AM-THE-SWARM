package main

// Odczyt metadanych GGUF potrzebnych do doboru kontekstu: liczba warstw, głowic klucz/wartość
// i ich rozmiar (pamięć podręczna kontekstu – KV cache) oraz kontekst, na którym model uczono.

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strings"
)

type ggufInfo struct {
	Arch     string
	Layers   int
	Heads    int
	KVHeads  int
	Embd     int
	KeyLen   int
	ValLen   int
	CtxTrain int
}

// kvPerToken – bajty pamięci podręcznej kontekstu na jeden token (f16, klucz + wartość).
func (g ggufInfo) kvPerToken() int64 {
	if g.Layers == 0 {
		return 0
	}
	kv := g.KVHeads
	if kv == 0 {
		kv = g.Heads
	}
	kl, vl := g.KeyLen, g.ValLen
	if kl == 0 && g.Heads > 0 {
		kl = g.Embd / g.Heads
	}
	if vl == 0 {
		vl = kl
	}
	return int64(g.Layers) * int64(kv) * int64(kl+vl) * 2
}

func readGGUF(path string) (ggufInfo, error) {
	var g ggufInfo
	f, err := os.Open(path)
	if err != nil {
		return g, err
	}
	defer f.Close()
	r := bufio.NewReaderSize(f, 1<<16)
	var magic [4]byte
	if _, err := io.ReadFull(r, magic[:]); err != nil || string(magic[:]) != "GGUF" {
		return g, fmt.Errorf("to nie jest plik GGUF")
	}
	var ver uint32
	binary.Read(r, binary.LittleEndian, &ver)
	if ver < 2 {
		return g, fmt.Errorf("stara wersja GGUF %d", ver)
	}
	var nTensors, nKV uint64
	binary.Read(r, binary.LittleEndian, &nTensors)
	if err := binary.Read(r, binary.LittleEndian, &nKV); err != nil || nKV > 1<<20 {
		return g, fmt.Errorf("uszkodzony nagłówek GGUF")
	}
	readStr := func() (string, error) {
		var n uint64
		if err := binary.Read(r, binary.LittleEndian, &n); err != nil {
			return "", err
		}
		if n > 1<<26 {
			return "", fmt.Errorf("za długi tekst w GGUF")
		}
		b := make([]byte, n)
		_, err := io.ReadFull(r, b)
		return string(b), err
	}
	size := map[uint32]int{0: 1, 1: 1, 2: 2, 3: 2, 4: 4, 5: 4, 6: 4, 7: 1, 10: 8, 11: 8, 12: 8}
	readNum := func(t uint32) (int64, error) {
		var v int64
		var err error
		switch t {
		case 0, 7:
			var x uint8
			err = binary.Read(r, binary.LittleEndian, &x)
			v = int64(x)
		case 1:
			var x int8
			err = binary.Read(r, binary.LittleEndian, &x)
			v = int64(x)
		case 2:
			var x uint16
			err = binary.Read(r, binary.LittleEndian, &x)
			v = int64(x)
		case 3:
			var x int16
			err = binary.Read(r, binary.LittleEndian, &x)
			v = int64(x)
		case 4:
			var x uint32
			err = binary.Read(r, binary.LittleEndian, &x)
			v = int64(x)
		case 5:
			var x int32
			err = binary.Read(r, binary.LittleEndian, &x)
			v = int64(x)
		case 10, 11:
			err = binary.Read(r, binary.LittleEndian, &v)
		default:
			_, err = r.Discard(size[t])
		}
		return v, err
	}
	nums := map[string]int64{}
	firstOf := map[string]int64{} // tablice (np. liczba głowic na warstwę) – pierwsza wartość
	for i := uint64(0); i < nKV; i++ {
		key, err := readStr()
		if err != nil {
			return g, err
		}
		var t uint32
		if err := binary.Read(r, binary.LittleEndian, &t); err != nil {
			return g, err
		}
		switch t {
		case 8:
			s, err := readStr()
			if err != nil {
				return g, err
			}
			if key == "general.architecture" {
				g.Arch = s
			}
		case 9:
			var et uint32
			var n uint64
			binary.Read(r, binary.LittleEndian, &et)
			if err := binary.Read(r, binary.LittleEndian, &n); err != nil {
				return g, err
			}
			for k := uint64(0); k < n; k++ {
				if et == 8 {
					if _, err := readStr(); err != nil {
						return g, err
					}
					continue
				}
				if _, ok := size[et]; !ok {
					return g, fmt.Errorf("nieznany typ tablicy w GGUF")
				}
				v, err := readNum(et)
				if err != nil {
					return g, err
				}
				if k == 0 {
					firstOf[key] = v
				}
			}
		default:
			if _, ok := size[t]; !ok {
				return g, fmt.Errorf("nieznany typ w GGUF")
			}
			v, err := readNum(t)
			if err != nil {
				return g, err
			}
			nums[key] = v
		}
	}
	get := func(name string) int {
		for _, k := range []string{g.Arch + "." + name} {
			if v, ok := nums[k]; ok {
				return int(v)
			}
			if v, ok := firstOf[k]; ok {
				return int(v)
			}
		}
		return 0
	}
	if g.Arch == "" {
		for k := range nums {
			if strings.HasSuffix(k, ".block_count") {
				g.Arch = strings.TrimSuffix(k, ".block_count")
			}
		}
	}
	g.Layers = get("block_count")
	g.Heads = get("attention.head_count")
	g.KVHeads = get("attention.head_count_kv")
	g.Embd = get("embedding_length")
	g.KeyLen = get("attention.key_length")
	g.ValLen = get("attention.value_length")
	g.CtxTrain = get("context_length")
	return g, nil
}
