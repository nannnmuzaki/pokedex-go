package pokecache

import (
	"bytes"
	"testing"
	"time"
)

func TestPokecache(t *testing.T) {
	t.Run("add and get", func(t *testing.T) {
		ttl := 5 * time.Second
		cache := NewCache(ttl)

		key := "https://example.com"
		value := []byte("testdata")

		if err := cache.Add(key, value); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		actual, exist := cache.Get(key)

		if !exist {
			t.Fatalf("expected to find key %q", key)
		}

		if !bytes.Equal(actual, value) {
			t.Fatalf("expected %q, got %q", value, actual)
		}
	})

	t.Run("get missing key", func(t *testing.T) {
		ttl := 5 * time.Second
		cache := NewCache(ttl)

		key := "https://example.com"

		value, exist := cache.Get(key)

		if exist {
			t.Fatalf("expected %t, got %t", false, exist)
		}

		if value != nil {
			t.Fatalf("expected %v, got %q", nil, value)
		}
	})

	t.Run("add entry before NewCache returns error", func(t *testing.T) {
		var cache Cache

		key := "https://example.com"
		value := []byte("testdata")

		if err := cache.Add(key, value); err == nil {
			t.Fatalf("expected error, got no error instead")
		}
	})
}

func TestReapLoop(t *testing.T) {
	const baseTime = 5 * time.Millisecond
	const waitTime = baseTime + 10*time.Millisecond

	cache := NewCache(baseTime)
	if err := cache.Add("https://example.com", []byte("testdata")); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if _, ok := cache.Get("https://example.com"); !ok {
		t.Fatalf("expected to find fresh key")
	}

	time.Sleep(waitTime)

	if _, ok := cache.Get("https://example.com"); ok {
		t.Fatalf("expected key to be reaped")
	}
}
