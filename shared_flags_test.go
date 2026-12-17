// Copyright (c) 2026, The Garble Authors.
// See LICENSE for licensing information.

package main

import (
	"crypto/sha256"
	"strings"
	"testing"
)

func TestSharedLiteralFlagCacheIdentity(t *testing.T) {
	oldCache, oldLiterals := sharedCache, flagLiterals
	oldShared, oldShort := flagLiteralsShared, flagLiteralsSharedShort
	defer func() {
		sharedCache, flagLiterals = oldCache, oldLiterals
		flagLiteralsShared, flagLiteralsSharedShort = oldShared, oldShort
	}()
	sharedCache = &sharedCacheType{BinaryContentID: []byte("test"), ListedPackages: newListedPackages()}
	flagLiterals = true
	seen := make(map[[sha256.Size]byte]string)
	for _, tc := range []struct {
		name          string
		shared, short bool
	}{
		{"default", false, false},
		{"long", true, false},
		{"short", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			flagLiteralsShared, flagLiteralsSharedShort = tc.shared, tc.short
			hash := addGarbleToHash([]byte("compiler"))
			if previous, ok := seen[hash]; ok {
				t.Fatalf("%s reuses the %s mode build cache", tc.name, previous)
			}
			seen[hash] = tc.name
			if again := addGarbleToHash([]byte("compiler")); again != hash {
				t.Fatal("literal mode cache identity is not deterministic")
			}
			var subprocess strings.Builder
			appendFlags(&subprocess, false)
			flags := make(map[string]bool)
			for _, flag := range strings.Fields(subprocess.String()) {
				flags[flag] = true
			}
			if !flags["-literals"] || flags["-literals-shared"] != tc.shared || flags["-literals-shared-short"] != tc.short {
				t.Fatalf("subprocess flags lose literal mode: %s", subprocess.String())
			}
		})
	}
}
