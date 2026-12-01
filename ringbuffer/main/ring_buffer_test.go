package main

import (
	"sync"
	"testing"
)

func TestRingBufferFIFOOverwriteAndEmpty(t *testing.T) {
	rb:=NewRingBuffer(3)

	// Empty pop should report wasEmpty == true.
	if val,empty := rb.pop(); !empty || val != 0 {
		t.Fatalf("expected empty pop (0, true), got (%d, %v)", val, empty)
	}

	// Fill to capacity: [10, 20, 30]
	for _, v := range []int8{10, 20, 30} {
		rb.push(v)
	}

	// Overwrite oldest (10): buffer should become [20, 30, 40]
	rb.push(40)

	expected := []int8{20, 30, 40}
	for i, want := range expected {
		got, empty := rb.pop()
		if empty {
			t.Fatalf("step %d: expected value %d, got empty buffer", i, want)
		}
		if got != want {
			t.Fatalf("step %d: expected %d, got %d", i, want, got)
		}
	}

	// Drained buffer should report empty again.
	if val, empty := rb.pop(); !empty || val != 0 {
		t.Fatalf("expected empty pop after drain (0, true), got (%d, %v)", val, empty)
	}
}

func TestRingBufferConcurrentRace(t *testing.T) {
	rb := NewRingBuffer(10)
	var wg sync.WaitGroup

	const producers = 8
	const itemsPerProducer = 25
	const consumers = 4
	const popsPerConsumer = 30

	for p := 0; p < producers; p++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < itemsPerProducer; j++ {
				rb.push(int8((id*itemsPerProducer + j) % 120))
			}
		}(p)
	}

	for c := 0; c < consumers; c++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < popsPerConsumer; j++ {
				rb.pop()
			}
		}()
	}

	wg.Wait()

	// Drain remaining items and verify count never exceeds maxSize.
	drained := 0
	for {
		_, empty := rb.pop()
		if empty {
			break
		}
		drained++
		if drained > int(rb.maxSize) {
			t.Fatalf("drained %d items, exceeding maxSize %d", drained, rb.maxSize)
		}
	}
}

func BenchmarkRingBufferMutexSlice(b *testing.B) {
	rb := NewRingBuffer(64)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		rb.push(int8(i))
		rb.pop()
	}
}