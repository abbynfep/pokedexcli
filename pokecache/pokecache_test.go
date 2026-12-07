package pokecache

import (
	"reflect"
	"testing"
	"time"
)

func TestCache(t *testing.T) {
	key := "foo"
	val := []byte{'f', 'o', 'o'}
	interval := time.Millisecond * 5
	emptyCache := make(map[string]cacheEntry)

	t.Run("#NewCache Initilizes with empty internal store", func(t *testing.T) {
		cache := NewCache(interval)
		internalStore := cache.internalStore
		if !reflect.DeepEqual(internalStore, emptyCache) {
			t.Fatalf("Did not initalize with an empty map. Got: %#v", internalStore)
		}
	})

	t.Run("#Get when key does not exist", func(t *testing.T) {
		cache := NewCache(interval)
		key := "foo"

		got, keyExisted := cache.Get(key)
		if got != nil || keyExisted != false {
			t.Fatalf("Non-existing Get failed. Expected: %v, %v, Got: %#v, %#v", nil, false, got, keyExisted)
		}
	})

	t.Run("#Get when the key exists", func(t *testing.T) {
		cache := NewCache(interval)
		cache.internalStore = map[string]cacheEntry{
			key: {
				createdAt: time.Now(),
				val:       val,
			},
		}

		got, keyExisted := cache.Get(key)
		if !reflect.DeepEqual(val, got) || keyExisted != true {
			t.Fatalf("Existing Get failed. Expected: %v, %v, Got: %#v, %#v", val, true, got, keyExisted)
		}
	})

	t.Run("#Add adds a value", func(t *testing.T) {
		cache := NewCache(interval)

		// Basic Add
		cache.Add(key, val)
		got := cache.internalStore[key]
		if !reflect.DeepEqual(val, got.val) {
			t.Fatalf(
				"Add failed. Expected: %v, Got: %#v",
				val, got,
			)
		}
	})

	t.Run("#Add updates the value", func(t *testing.T) {
		cache := NewCache(interval)
		oldVal := []byte{'b', 'a', 'r'}
		cache.internalStore = map[string]cacheEntry{
			key: {
				createdAt: time.Now(),
				val:       oldVal,
			},
		}

		cache.Add(key, val)
		got := cache.internalStore[key]
		if !reflect.DeepEqual(val, got.val) {
			t.Fatalf(
				"Add failed. Expected: %v, Got: %#v",
				val, got,
			)
		}

		if reflect.DeepEqual(val, oldVal) {
			t.Fatalf("The test data corrupted this test. The new and old values must be different.")
		}
	})

	t.Run("#Delete existing key", func(t *testing.T) {
		cache := NewCache(interval)

		// Add to the cache
		cache.internalStore = map[string]cacheEntry{
			key: {
				createdAt: time.Now(),
				val:       val,
			},
		}

		cache.Delete(key)
		newValue, ok := cache.internalStore[key]

		if (newValue.val != nil) || (newValue.createdAt != time.Time{}) || ok {
			t.Fatalf(
				"NewValue.val: %#v, newValue.createdAt: %#v, ok: %#v",
				newValue.val, newValue.createdAt, ok,
			)
		}
	})

	t.Run("#Delete non-existing key", func(t *testing.T) {
		cache := NewCache(interval)

		// Add to the cache
		cache.internalStore = emptyCache

		cache.Delete(key)
		got, ok := cache.internalStore[key]

		if (got.val != nil) || (got.createdAt != time.Time{}) || ok {
			t.Fatalf(
				"got.val: %#v, got.createdAt: %#v, ok: %#v",
				got.val, got.createdAt, ok,
			)
		}
	})

	t.Run("#ReapLoop removes entries older than interval", func(t *testing.T) {
		// Need to have enough time to show that it existed at one time
		cache := NewCache(interval)
		cache.internalStore[key] = cacheEntry{
			createdAt: time.Now().Add(time.Second * 1),
			val:       val,
		}

		// Give the ReapLoop time to perform
		time.Sleep(time.Millisecond * 1500)
		got, ok := cache.internalStore[key]
		if (got.val != nil) || (got.createdAt != time.Time{}) || ok {
			t.Fatalf(
				"got.val: %#v, got.createdAt: %#v, ok: %#v",
				got.val, got.createdAt, ok,
			)
		}
	})

	t.Run("#ReapLoop works on empty cache", func(t *testing.T) {
		cache := NewCache(interval)
		cache.internalStore = emptyCache

		sleepInterval := time.Millisecond * 200
		if sleepInterval <= interval {
			t.Fatal("Sleep interval must be longer than ReapLoop interval")
		}
		time.Sleep(sleepInterval)

		if !reflect.DeepEqual(cache.internalStore, emptyCache) {
			t.Fatalf("Internal Store should be empty. Got: %#v", cache.internalStore)
		}
	})

	t.Run("#ReapLoop does not delete entries before interval", func(t *testing.T) {
		cache := NewCache(interval)
		longInterval := time.Hour * 1000
		sleepInterval := time.Second * 1

		if (longInterval <= interval) || (sleepInterval <= interval) || (sleepInterval >= longInterval) {
			t.Fatalf("longInterval must be longer than ReapLoop interval and sleepInterval, and sleepInterval must be longer than ReapLoop interval")
		}

		cacheEntryExpirationTime := time.Now().Add(longInterval)
		cache.internalStore[key] = cacheEntry{
			createdAt: cacheEntryExpirationTime,
			val:       val,
		}

		time.Sleep(sleepInterval)

		got, ok := cache.internalStore[key]
		if (got.createdAt != cacheEntryExpirationTime) || !reflect.DeepEqual(got.val, val) || (!ok) {
			t.Fatalf(
				"EXPECTED: createdAt: %v, val: %v, ok: %v. GOT: createdAt: %#v, val: %#v, ok: %#v",
				cacheEntryExpirationTime, val, true, got.createdAt, got.val, ok,
			)
		}
	})
}
