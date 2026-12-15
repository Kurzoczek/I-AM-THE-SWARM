package main

// Odczyt metadanych GGUF potrzebnych do doboru kontekstu: liczba warstw, głowic klucz/wartość
// i ich rozmiar (pamięć podręczna kontekstu – KV cache) oraz kontekst, na którym model uczono.
// Also the tokenizer (to check whether a small model can be a speculative-decoding draft for a
// bigger one) and the number of experts (MoE models).

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"hash/fnv"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

type ggufInfo struct {
	Name, FileType, Adapter, BaseName, BaseRepo string
	Arch                                        string
	Layers                                      int
	Heads                                       int
	KVHeads                                     int
	Embd                                        int
	KeyLen                                      int
	ValLen                                      int
	CtxTrain                                    int

	Embedding   bool // has a pooling type – an embedding/reranking model
	Experts     int  // MoE: experts per layer (0 – a dense model)
	ExpertsUsed int  // MoE: experts active per token

	TokModel  string   // tokenizer.ggml.model (vocabulary type)
	BOS, EOS  int64    // special token ids (-1 – not set)
	AddBOS    int64    // tokenizer.ggml.add_bos_token: 1/0, -1 – not set
	AddEOS    int64    // tokenizer.ggml.add_eos_token: 1/0, -1 – not set
	tokenHash []uint64 // hash of every token text, in id order
}

// draftCompatible – the same checks llama.cpp makes before speculative decoding
// (common_speculative_are_compatible): vocabulary type, BOS/EOS, at most 128 tokens of size
// difference and identical token texts from id 5 on. llama-server refuses to start otherwise.
func draftCompatible(target, draft ggufInfo) bool {
	const maxVocabDiff, firstChecked = 128, 5
	if target.TokModel == "" || target.TokModel != draft.TokModel {
		return false
	}
	if target.AddBOS != draft.AddBOS || (target.AddBOS == 1 && target.BOS != draft.BOS) {
		return false
	}
	if target.AddEOS != draft.AddEOS || (target.AddEOS == 1 && target.EOS != draft.EOS) {
		return false
	}
	nt, nd := len(target.tokenHash), len(draft.tokenHash)
	if nt == 0 || nd == 0 || absInt(nt-nd) > maxVocabDiff {
		return false
	}
	for i := firstChecked; i < minInt(nt, nd); i++ {
		if target.tokenHash[i] != draft.tokenHash[i] {
			return false
		}
	}
	return true
}

// ggufCache – metadata of model files, read once per file version (the token list of a model
// has up to ~250 thousand entries).
var ggufCache struct {
	sync.Mutex
	m map[string]ggufCached
}

type ggufCached struct {
	size int64
	mod  time.Time
	info ggufInfo
	err  error
}

// readGGUFCached – readGGUF, remembered while the file does not change.
func readGGUFCached(path string) (ggufInfo, error) {
	st, err := os.Stat(path)
	if err != nil {
		return ggufInfo{}, err
	}
	ggufCache.Lock()
	if c, ok := ggufCache.m[path]; ok && c.size == st.Size() && c.mod.Equal(st.ModTime()) {
		ggufCache.Unlock()
		return c.info, c.err
	}
	ggufCache.Unlock()
	info, err := readGGUF(path)
	ggufCache.Lock()
	if ggufCache.m == nil {
		ggufCache.m = map[string]ggufCached{}
	}
	ggufCache.m[path] = ggufCached{st.Size(), st.ModTime(), info, err}
	ggufCache.Unlock()
	return info, err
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

func readGGUF(path string) (ggufInfo, error) { return readGGUFFields(path, false) }

// During directory searches do not retain tokenizer vocabularies for hundreds of files.
func readGGUFFields(path string, metadataOnly bool) (ggufInfo, error) {
	g := ggufInfo{BOS: -1, EOS: -1, AddBOS: -1, AddEOS: -1}
	f, err := os.Open(path)
	if err != nil {
		return g, err
	}
	defer f.Close()
	var source io.Reader = f
	if metadataOnly {
		source = io.LimitReader(f, 64<<20)
	}
	r := bufio.NewReaderSize(source, 1<<16)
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
		if n > 1<<26 || (metadataOnly && n > 1<<20) {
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
			switch key {
			case "general.name":
				g.Name = s
			case "general.type":
				g.FileType = s
			case "adapter.type":
				g.Adapter = s
			case "general.base_model.0.name":
				g.BaseName = s
			case "general.base_model.0.repo_url":
				g.BaseRepo = s
			case "general.architecture":
				g.Arch = s
			case "tokenizer.ggml.model":
				g.TokModel = s
			}
		case 9:
			var et uint32
			var n uint64
			binary.Read(r, binary.LittleEndian, &et)
			if err := binary.Read(r, binary.LittleEndian, &n); err != nil {
				return g, err
			}
			if metadataOnly && strings.HasPrefix(key, "tokenizer.") {
				// Tokenizer data is irrelevant here. Skip it without hashing or allocating token strings.
				if n > 1<<24 {
					return g, fmt.Errorf("zbyt długa tablica")
				}
				if et == 8 {
					for k := uint64(0); k < n; k++ {
						var length uint64
						if binary.Read(r, binary.LittleEndian, &length) != nil || length > 1<<24 {
							return g, fmt.Errorf("zły token")
						}
						if _, err := r.Discard(int(length)); err != nil {
							return g, err
						}
					}
				} else if width, ok := size[et]; ok {
					if _, err := r.Discard(int(n) * width); err != nil {
						return g, err
					}
				} else {
					return g, fmt.Errorf("zły typ tokenów")
				}
				continue
			}
			hashTokens := key == "tokenizer.ggml.tokens" && et == 8 && n < 1<<22
			if hashTokens {
				g.tokenHash = make([]uint64, 0, n)
			}
			for k := uint64(0); k < n; k++ {
				if et == 8 {
					s, err := readStr()
					if err != nil {
						return g, err
					}
					if hashTokens {
						h := fnv.New64a()
						h.Write([]byte(s))
						g.tokenHash = append(g.tokenHash, h.Sum64())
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
	_, g.Embedding = nums[g.Arch+".pooling_type"]
	g.Experts = get("expert_count")
	g.ExpertsUsed = get("expert_used_count")
	num := func(key string, def int64) int64 {
		if v, ok := nums[key]; ok {
			return v
		}
		return def
	}
	g.BOS, g.EOS = num("tokenizer.ggml.bos_token_id", -1), num("tokenizer.ggml.eos_token_id", -1)
	g.AddBOS, g.AddEOS = num("tokenizer.ggml.add_bos_token", -1), num("tokenizer.ggml.add_eos_token", -1)
	return g, nil
}
