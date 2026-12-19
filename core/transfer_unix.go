//go:build !windows

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func nativeModelCopy(ctx context.Context, src, dst string) error {
	if !filepath.IsAbs(src) || !filepath.IsAbs(dst) {
		return fmt.Errorf("wymagana ścieżka bezwzględna")
	}
	// Fixed OS binary and separate argv entries: paths are never shell input.
	program := "/bin/cp"
	if isAndroid() {
		program = "/system/bin/cp"
	} else if _, err := os.Stat(program); err != nil {
		program = "/usr/bin/cp"
	}
	cmd := exec.CommandContext(ctx, program, src, dst)
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if e, ok := err.(*exec.ExitError); ok {
			return fmt.Errorf("%s: %w: %.512s", program, err, e.Stderr)
		}
		return err
	}
	return ctx.Err()
}
