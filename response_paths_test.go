// Copyright (c) 2026, The Garble Authors.
// See LICENSE for licensing information.

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestToolResponseFilePaths(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "input.go")
	output := filepath.Join(dir, `output\archive.o`)
	if err := os.MkdirAll(filepath.Dir(output), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, []byte("package p\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	toolDir, err := exec.Command("go", "env", "GOTOOLDIR").Output()
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"-I", strings.Repeat("long", 5000), "-o", output, source}
	previous := sharedTempDir
	sharedTempDir = dir
	t.Cleanup(func() { sharedTempDir = previous })
	cmd := exec.Command(filepath.Join(strings.TrimSpace(string(toolDir)), "compile"), args...)
	cleanup, err := toolResponseFile(cmd, "compile")
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	if len(cmd.Args) != 2 || !strings.HasPrefix(cmd.Args[1], "@") {
		t.Fatal("long tool arguments were not moved into a response file")
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compiler response file: %v\n%s", err, out)
	}
	if _, err := os.Stat(output); err != nil {
		t.Fatalf("response file did not preserve output path: %v", err)
	}
}
