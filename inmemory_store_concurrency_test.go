package main

import (
	"bytes"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

func TestInMemoryMapStore_ConcurrentAccess(t *testing.T) {
	a := bytes.Repeat([]byte("a"), 1024)
	b := bytes.Repeat([]byte("b"), 1024)
	store := mustNewInMemoryMapStore(t, nil)
	start := make(chan struct{})
	var wg sync.WaitGroup

	for _, value := range [][]byte{a, b} {
		wg.Go(func() {
			<-start
			for range 100 {
				if err := store.put("key", value); err != nil {
					t.Errorf("put: %v", err)
					return
				}
			}
		})
	}
	wg.Go(func() {
		<-start
		for range 100 {
			if err := store.delete("key"); err != nil && !errors.Is(err, errNotFound) {
				t.Errorf("delete: %v", err)
				return
			}
		}
	})
	wg.Go(func() {
		<-start
		for range 100 {
			got, err := store.get("key")
			if errors.Is(err, errNotFound) {
				continue
			}
			if err != nil {
				t.Errorf("get: %v", err)
				return
			}
			if !bytes.Equal(got, a) && !bytes.Equal(got, b) {
				t.Error("get returned a value that was never put")
				return
			}
		}
	})
	close(start)
	wg.Wait()
}

func TestInMemoryMapStore_ConcurrentDelete(t *testing.T) {
	store := mustNewInMemoryMapStore(t, map[string][]byte{"key": []byte("value")})
	start := make(chan struct{})
	var successes atomic.Int32
	var wg sync.WaitGroup

	for range 8 {
		wg.Go(func() {
			<-start
			if err := store.delete("key"); err == nil {
				successes.Add(1)
			} else if !errors.Is(err, errNotFound) {
				t.Errorf("delete: %v", err)
			}
		})
	}
	close(start)
	wg.Wait()

	if n := successes.Load(); n != 1 {
		t.Errorf("got %d successful deletes, want exactly 1", n)
	}
	if _, err := store.get("key"); !errors.Is(err, errNotFound) {
		t.Errorf("get after delete: got %v, want errNotFound", err)
	}
}
