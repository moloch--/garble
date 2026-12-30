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
	encoded, err := cmdgoQuotedJoin(args)
	if err != nil {
		t.Fatal(err)
	}
	response := filepath.Join(dir, "args.rsp")
	if err := os.WriteFile(response, []byte(encoded), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(filepath.Join(strings.TrimSpace(string(toolDir)), "compile"), "@"+response)
	// TODO: preserve the output path when writing tool response files.
	// The current quoting either fails or writes an archive at a different path.
	if out, err := cmd.CombinedOutput(); err == nil {
		if _, err := os.Stat(output); err == nil {
			t.Fatalf("unexpectedly preserved response-file output path: %s", out)
		}
	}
}
