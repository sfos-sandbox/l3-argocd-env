package main

import (
	"runtime"
	"testing"
)

// The default startup cache must fit well inside the pod's 96Mi memory
// limit; a 160 MiB default got the pod OOMKilled before /readyz.
func TestWarmDefaultFitsMemoryLimit(t *testing.T) {
	t.Setenv("L3_CACHE_MB", "")
	if err := warm(); err != nil {
		t.Fatal(err)
	}
	if got := len(prefix) * 8; got > 32<<20 {
		t.Fatalf("default cache is %d MiB, want <= 32 MiB", got>>20)
	}
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	if m.HeapAlloc > 48<<20 {
		t.Fatalf("heap after warm is %d MiB, want <= 48 MiB", m.HeapAlloc>>20)
	}
}

func TestWarmOverride(t *testing.T) {
	t.Setenv("L3_CACHE_MB", "1")
	if err := warm(); err != nil {
		t.Fatal(err)
	}
	if len(prefix) != 1<<20/8 || prefix[3] != 6 {
		t.Fatalf("len=%d prefix[3]=%d", len(prefix), prefix[3])
	}
	t.Setenv("L3_CACHE_MB", "x")
	if err := warm(); err == nil {
		t.Fatal("want error for bad L3_CACHE_MB")
	}
}
