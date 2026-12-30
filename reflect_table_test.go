// Copyright (c) 2026, The Garble Authors.
// See LICENSE for licensing information.

package main

import (
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
)

func TestReflectTableMode(t *testing.T) {
	mode := reflectTablePlain
	if err := mode.Set("encoded"); err != nil || mode != reflectTableEncoded {
		t.Fatalf("Set(encoded) = %q, %v", mode, err)
	}
	if err := mode.Set("invalid"); err == nil || mode != reflectTableEncoded {
		t.Fatalf("Set(invalid) = %q, %v", mode, err)
	}
	if err := mode.Set("plain"); err != nil || mode != reflectTablePlain {
		t.Fatalf("Set(plain) = %q, %v", mode, err)
	}
}

func TestReflectTableKey(t *testing.T) {
	oldSeed, oldMode := flagSeed, flagReflectTable
	t.Cleanup(func() { flagSeed, flagReflectTable = oldSeed, oldMode })

	flagSeed.bytes = []byte("12345678")
	first := reflectTableKey()
	if got := hex.EncodeToString(first[:]); got != "b3830974d88ecbed6c359dce6d88581e347ba01b8ccb268b109b5f0563a21553" {
		t.Fatalf("fixed-seed key = %s", got)
	}
	if got := reflectTableKeyHex(); len(got) != 64 || got != hex.EncodeToString(first[:]) {
		t.Fatalf("hex key = %q", got)
	}
	if again := reflectTableKey(); again != first {
		t.Fatal("fixed seed did not reproduce the key")
	}
	flagSeed.bytes = []byte("87654321")
	if second := reflectTableKey(); second == first {
		t.Fatal("different seeds produced the same key")
	}

	flagReflectTable = reflectTablePlain
	var plain strings.Builder
	appendFlags(&plain, true)
	flagReflectTable = reflectTableEncoded
	var encoded strings.Builder
	appendFlags(&encoded, true)
	if plain.String() == encoded.String() || !strings.Contains(plain.String(), "-reflect-table=plain") || !strings.Contains(encoded.String(), "-reflect-table=encoded") {
		t.Fatalf("mode missing from build identity: plain=%q encoded=%q", plain.String(), encoded.String())
	}
}

func TestReflectTableKeyUnseededRuntimeAction(t *testing.T) {
	oldSeed, oldCache := flagSeed, sharedCache
	t.Cleanup(func() { flagSeed, sharedCache = oldSeed, oldCache })

	flagSeed = seedFlag{}
	runtimePkg := &listedPackage{ImportPath: "runtime"}
	sharedCache = &sharedCacheType{ListedPackages: newListedPackages()}
	sharedCache.ListedPackages.set("runtime", runtimePkg)
	runtimePkg.GarbleActionID = [32]byte{1}
	first := reflectTableKey()
	runtimePkg.GarbleActionID = [32]byte{2}
	second := reflectTableKey()
	if first == second {
		t.Fatal("different runtime action IDs produced the same unseeded key")
	}

	flagSeed.bytes = []byte("12345678")
	seeded := reflectTableKey()
	runtimePkg.GarbleActionID = [32]byte{3}
	if got := reflectTableKey(); got != seeded {
		t.Fatal("runtime action ID changed an explicitly seeded key")
	}
}

func TestReflectTableEncoding(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	large := make([]byte, 1<<20+17)
	for i := range large {
		large[i] = byte(i*197 + i>>8)
	}
	arbitrary := make([]byte, 3*256)
	for i := range arbitrary {
		arbitrary[i] = byte(i)
	}
	for _, test := range []struct {
		name string
		data string
	}{
		{"empty", ""},
		{"large", string(large)},
		{"nonASCII", strings.Repeat("名前-μέθοδος-🙂\n", 100)},
		{"arbitraryBytes", string(arbitrary)},
	} {
		t.Run(test.name, func(t *testing.T) {
			encoded := encodeReflectTable(test.data, key)
			if len(encoded) != len(test.data) {
				t.Fatalf("encoded length = %d, want %d", len(encoded), len(test.data))
			}
			if test.data != "" && encoded == test.data {
				t.Fatal("encoding did not change the data")
			}
			if got := _decodeOriginalNames(encoded, string(key)); got != test.data {
				t.Fatalf("round trip mismatch: got %d bytes, want %d", len(got), len(test.data))
			}
			if got := _decodeOriginalNames(test.data, ""); got != test.data {
				t.Fatal("empty key did not preserve plaintext")
			}
		})
	}
}

func TestOriginalNamesInitLargeEncoded(t *testing.T) {
	oldReplacer := _originalNamesReplacer
	t.Cleanup(func() { _originalNamesReplacer = oldReplacer })

	const pairCount = 4096
	pairs := make([]string, 0, 2*pairCount)
	for i := range pairCount {
		pairs = append(pairs, fmt.Sprintf("obfuscated%04d", i), fmt.Sprintf("OriginalName%04d", i))
	}
	key := []byte("0123456789abcdef0123456789abcdef")
	data := strings.Join(pairs, "\n") + "\n"
	_originalNamesInit(encodeReflectTable(data, key), string(key))
	for i := 0; i < len(pairs); i += 2 {
		if got := _originalNames(pairs[i]); got != pairs[i+1] {
			t.Fatalf("_originalNames(%q) = %q, want %q", pairs[i], got, pairs[i+1])
		}
	}
}

func TestOriginalNamesInitEncoded(t *testing.T) {
	oldReplacer := _originalNamesReplacer
	t.Cleanup(func() { _originalNamesReplacer = oldReplacer })

	key := []byte("0123456789abcdef0123456789abcdef")
	data := strings.Join([]string{
		"encodedType", "Av1DistinctiveRecord",
		"encodedField", "Av1非ASCIIField",
	}, "\n") + "\n"
	_originalNamesInit(encodeReflectTable(data, key), string(key))
	input := "struct { encodedField string; value *encodedType }"
	want := "struct { Av1非ASCIIField string; value *Av1DistinctiveRecord }"
	if got := _originalNames(input); got != want {
		t.Fatalf("_originalNames(%q) = %q, want %q", input, got, want)
	}

	_originalNamesReplacer = nil
	_originalNamesInit("", string(key))
	if _originalNamesReplacer != nil {
		t.Fatal("empty table created a replacer")
	}
	if first, second := encodeReflectTable(data, key), encodeReflectTable(data, key); first != second {
		t.Fatal("encoding is not deterministic")
	}
}
