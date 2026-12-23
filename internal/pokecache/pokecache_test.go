package pokecache

import (
	"testing"
	"bytes"
	"time"
)

func TestCacheAdd(t *testing.T) {
	testAddCache := &Cache{cache: map[string]cacheEntry{}}

	testAddCache.Add("test", []byte("testing"))

	want := []byte("testing")
	got, _ := testAddCache.cache["test"]

	compare := bytes.Equal(want, got.val)

	if !compare {
        t.Fatalf("got %q, want %q", got.val, want)
    }
	
}

func TestCacheReplace(t *testing.T) {
	testAddCache := &Cache{cache: map[string]cacheEntry{}}

	testAddCache.Add("test", []byte("testing"))
	testAddCache.Add("second", []byte("further"))
	testAddCache.Add("test", []byte("replacement"))

	// Tests replacement
	want := []byte("replacement")
	got, _ := testAddCache.cache["test"]

	compare := bytes.Equal(want, got.val)

	// Checks if Add didn't wipe the cache
	wipeWant := []byte("further")
	wipeGot, _ := testAddCache.cache["second"]

	check := bytes.Equal(wipeWant, wipeGot.val)

	if !check {
		t.Fatalf("Add test wiped cache")
	}

	if !compare {
        t.Fatalf("got %q, want %q", got.val, want)
    }
	
}

func TestCacheGet(t *testing.T) {
	testGetCache := &Cache{cache: map[string]cacheEntry{"test": {val: []byte("testing")}}}

	want := []byte("testing")
	got, ok := testGetCache.Get("test")

	compare := bytes.Equal(want, got)

	if !compare {
        t.Fatalf("got %q, want %q", got, want)
    }

	if !ok {
		t.Fatalf("got false, want true")
	}
	
}

func TestCacheMissing(t *testing.T) {
	testGetCache := &Cache{cache: map[string]cacheEntry{"test": {val: []byte("testing")}}}

	val, ok := testGetCache.Get("missing")

	if val != nil {
        t.Fatalf("got %v on empty test", val)
    }

	if ok {
        t.Fatalf("got %v on empty test", val)
    }

}

func TestCacheCreation(t *testing.T) {
	interval := 5 * time.Second
	testCreateCache := NewCache(interval)

	testCreateCache.Add("test", []byte("testing"))

	want := []byte("testing")
	got, ok := testCreateCache.Get("test")

	compare := bytes.Equal(want, got)

	if !compare {
        t.Fatalf("got %q, want %q", got, want)
    }

	if !ok {
		t.Fatalf("got false, want true")
	}
}

func TestCacheCleanup(t *testing.T) {
	interval := 1 * time.Second
	testCreateCache := NewCache(interval)

	testCreateCache.Add("test", []byte("testing"))

	time.Sleep(4 * interval)

	val, ok := testCreateCache.Get("test")

	if val != nil {
        t.Fatalf("got %v on empty test", val)
    }

	if ok {
        t.Fatalf("got %v on empty test", val)
    }
}