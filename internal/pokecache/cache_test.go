package pokecache

import (
	"bytes"
	"testing"
)

func TestPokecache(t *testing.T) {
	t.Run("add and get", func(t *testing.T) {
		cache := NewCache()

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
		cache := NewCache()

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
