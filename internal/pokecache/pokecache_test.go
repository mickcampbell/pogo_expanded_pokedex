package pokecache

import "testing"
import "bytes"

func TestCacheAdd(t *testing.T) {
	testAddCache := Cache{cache: map[string][]byte{},}

	testAddCache.Add("test", []byte("testing"))

	want := []byte("testing")
	got, _ := testAddCache.cache["test"]

	compare := bytes.Equal(want, got)

	if !compare {
        t.Fatalf("got %q, want %q", got, want)
    }
	
}

func TestCacheReplace(t *testing.T) {
	testAddCache := Cache{cache: map[string][]byte{},}

	testAddCache.Add("test", []byte("testing"))
	testAddCache.Add("second", []byte("further"))
	testAddCache.Add("test", []byte("replacement"))

	// Tests replacement
	want := []byte("replacement")
	got, _ := testAddCache.cache["test"]

	compare := bytes.Equal(want, got)

	// Checks if Add didn't wipe the cache
	wipeWant := []byte("further")
	wipeGot, _ := testAddCache.cache["second"]

	check := bytes.Equal(wipeWant, wipeGot)

	if !check {
		t.Fatalf("Add test wiped cache")
	}

	if !compare {
        t.Fatalf("got %q, want %q", got, want)
    }
	
}

func TestCacheGet(t *testing.T) {
	testGetCache := Cache{cache: map[string][]byte{"test": []byte("testing")},}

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
	testGetCache := Cache{cache: map[string][]byte{"test": []byte("testing")},}

	val, ok := testGetCache.Get("missing")

	if val != nil {
        t.Fatalf("got %q on empty test", val)
    }

	if ok {
        t.Fatalf("got %q on empty test", val)
    }

}