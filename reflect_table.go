// Copyright (c) 2026, The Garble Authors.
// See LICENSE for licensing information.

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

type reflectTableMode string

const (
	reflectTablePlain   reflectTableMode = "plain"
	reflectTableEncoded reflectTableMode = "encoded"
)

func (m reflectTableMode) String() string { return string(m) }

func (m *reflectTableMode) Set(value string) error {
	switch mode := reflectTableMode(value); mode {
	case reflectTablePlain, reflectTableEncoded:
		*m = mode
		return nil
	default:
		return fmt.Errorf("must be %q or %q", reflectTablePlain, reflectTableEncoded)
	}
}

func reflectTableKey() [sha256.Size]byte {
	const domain = "mvdan.cc/garble/reflect-table\x00"
	seed := flagSeed.bytes
	if !flagSeed.present() {
		runtimePkg, _ := sharedCache.ListedPackages.get("runtime")
		seed = runtimePkg.GarbleActionID[:]
	}
	return sha256.Sum256(append([]byte(domain), seed...))
}

func reflectTableKeyHex() string {
	key := reflectTableKey()
	return hex.EncodeToString(key[:])
}

func encodeReflectTable(data string, key []byte) string {
	if len(key) == 0 {
		return data
	}
	encoded := []byte(data)
	for i := range encoded {
		encoded[i] ^= key[i%len(key)] ^ byte(i) ^ byte(i>>8)
	}
	return string(encoded)
}
