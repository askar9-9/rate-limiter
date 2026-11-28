package memory

import (
	"bytes"
	"strconv"
	"sync"
	"testing"
)

func TestConcurrentSet(t *testing.T) {
	ctx := t.Context()
	count := 1000

	mry := NewInMemory()
	wg := &sync.WaitGroup{}

	wg.Add(count)
	for i := 0; i < count; i++ {
		go func() {
			defer wg.Done()

			key := strconv.Itoa(i)

			err := mry.Set(ctx, strconv.Itoa(i), []byte("val: "+key))
			if err != nil {
				t.Errorf("Set(%q): unexpected error: %v", key, err)
			}
		}()
	}

	wg.Wait()

	for i := 0; i < count; i++ {
		key := strconv.Itoa(i)
		data, err := mry.Get(ctx, strconv.Itoa(i))
		if err != nil {
			t.Errorf("Get(%q): unexpected error: %v", key, err)
		}

		check := []byte("val: " + key)
		if !bytes.Equal(data, check) {
			t.Errorf("Get(%q): got:(%q) want:(%q)", key, data, check)
		}
	}
}
