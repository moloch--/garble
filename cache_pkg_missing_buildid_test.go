// Copyright (c) 2026, The Garble Authors.
// See LICENSE for licensing information.

package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/rogpeppe/go-internal/cache"
)

func TestPkgCacheMissingBuildID(t *testing.T) {
	for _, buildID := range []string{"", "action/content"} {
		for _, seeded := range []bool{false, true} {
			t.Run(fmt.Sprintf("buildID=%q/seeded=%v", buildID, seeded), func(t *testing.T) {
				fsCache, err := cache.Open(t.TempDir())
				if err != nil {
					t.Fatal(err)
				}
				restoreOnCleanup(t, &openCache)
				openCache = func() (*cache.Cache, error) { return fsCache, nil }
				restoreOnCleanup(t, &flagLiterals)
				flagLiterals = false
				lpkg := &listedPackage{ImportPath: "example/without-build-id", Name: "p", Standard: true, BuildID: buildID}
				if buildID != "" {
					lpkg.GarbleActionID[0] = 1
				}
				// A missing BuildID leaves the zero key shared by all binary
				// versions. Seed it with an older map-format package record.
				seed := []byte{0x80}
				if buildID != "" {
					seed, err = (&pkgCache{ReflectAPIs: map[string]map[int]bool{"cached": {1: true}}}).MarshalMsg(nil)
					if err != nil {
						t.Fatal(err)
					}
				}
				if seeded {
					if err := fsCache.PutBytes(lpkg.GarbleActionID, seed); err != nil {
						t.Fatal(err)
					}
				}
				computed, err := loadPkgCache(lpkg, nil, nil, nil, nil)
				// TODO: ignore persistent cache records without an original BuildID.
				if buildID == "" && seeded {
					if err == nil || !strings.Contains(err.Error(), "attempted to decode type") {
						t.Fatalf("expected stale unkeyed record to fail decoding: %v", err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				if seeded && buildID != "" {
					if !computed.ReflectAPIs["cached"][1] {
						t.Fatal("keyed package did not reuse its persistent record")
					}
				} else if !computed.ReflectAPIs["reflect.TypeOf"][0] {
					t.Fatal("package facts were not computed")
				}
				wantPersistent := true // TODO: do not persist packages without a BuildID.
				filename, _, err := fsCache.GetFile(lpkg.GarbleActionID)
				if !seeded && !wantPersistent {
					if err == nil {
						t.Fatal("package without a BuildID populated the persistent cache")
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				data, err := os.ReadFile(filename)
				if err != nil {
					t.Fatal(err)
				}
				if seeded {
					if !bytes.Equal(data, seed) {
						t.Fatalf("existing record changed: %x", data)
					}
				} else {
					var persisted pkgCache
					if _, err := persisted.UnmarshalMsg(data); err != nil || !persisted.ReflectAPIs["reflect.TypeOf"][0] {
						t.Fatalf("keyed package facts were not persisted: %v", err)
					}
				}
			})
		}
	}
}
