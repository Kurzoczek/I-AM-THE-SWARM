package main

import (
	"runtime"
	"strings"
	"testing"
)

func TestPickAsset(t *testing.T) {
	names := func(ns ...string) []ghAsset {
		var out []ghAsset
		for _, n := range ns {
			out = append(out, ghAsset{Name: n})
		}
		return out
	}
	sd := names("sd-master-abc1234-bin-win-avx2-x64.zip", "sd-master-abc1234-bin-win-avx512-x64.zip", "sd-master-abc1234-bin-win-cuda12-x64.zip",
		"sd-master-abc1234-bin-win-vulkan-x64.zip", "sd-master-abc1234-bin-Linux-Ubuntu-24.04-x86_64.zip", "sd-master-abc1234-bin-Darwin-macOS-15.6-arm64.zip",
		"cudart-sd-bin-win-cu12-x64.zip")
	p := *instFind("sd")
	want := map[string]string{"linux/amd64": "sd-master-abc1234-bin-Linux-Ubuntu-24.04-x86_64.zip", "windows/amd64": "sd-master-abc1234-bin-win-avx2-x64.zip",
		"darwin/arm64": "sd-master-abc1234-bin-Darwin-macOS-15.6-arm64.zip", "linux/arm64": "", "windows/386": "", "darwin/amd64": ""}
	for k, w := range want {
		os, ar, _ := strings.Cut(k, "/")
		a, ok := pickAssetFor(p, sd, os, ar)
		if ok != (w != "") || a.Name != w {
			t.Fatalf("sd %s: %v %q, chcę %q", k, ok, a.Name, w)
		}
	}
	var a ghAsset
	var ok bool
	cf := names("cloudflared-linux-amd64", "cloudflared-linux-amd64.deb", "cloudflared-windows-amd64.exe", "cloudflared-darwin-arm64.tgz")
	a, ok = pickAsset(*instFind("cloudflared"), cf)
	if runtime.GOOS == "linux" && runtime.GOARCH == "amd64" && (!ok || a.Name != "cloudflared-linux-amd64") {
		t.Fatalf("cloudflared: %q", a.Name)
	}
	ll := names("llama-b8064-bin-ubuntu-x64.tar.gz", "llama-b8064-bin-ubuntu-vulkan-x64.tar.gz", "llama-b8064-bin-win-cpu-x64.zip", "llama-b8064-bin-win-cuda-12.4-x64.zip")
	a, ok = pickAsset(*instFind("llama"), ll)
	if runtime.GOOS == "linux" && runtime.GOARCH == "amd64" && (!ok || a.Name != "llama-b8064-bin-ubuntu-x64.tar.gz") {
		t.Fatalf("llama: %q", a.Name)
	}
	if _, err := safeJoin("/tmp/x", "../etc/passwd"); err == nil {
		t.Fatal("safeJoin przepuścił ../")
	}
}

func TestToolArgs(t *testing.T) {
	vals := map[string]string{"image": "", "prompt": "kot w kapeluszu", "out": "/o"}
	sub := func(s string) string {
		for k, v := range vals {
			s = strings.ReplaceAll(s, "{"+k+"}", v)
		}
		return s
	}
	got := strings.Join(toolArgs([]string{"-p", "{prompt}", "[-i {image} --strength 0.7]", "-o", "{out}/a.png"}, vals, sub), "|")
	if got != "-p|kot w kapeluszu|-o|/o/a.png" {
		t.Fatal(got)
	}
	vals["image"] = "/x/y z.png"
	got = strings.Join(toolArgs([]string{"[-i {image} --strength 0.7]"}, vals, sub), "|")
	if got != "-i|/x/y z.png|--strength|0.7" {
		t.Fatal(got)
	}
}
