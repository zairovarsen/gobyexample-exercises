//go:build !solution

// Package statefulgoroutines contains exercises for https://gobyexample.com/stateful-goroutines
//
// Run the tests for this section with:
//
//	go test ./45-stateful-goroutines/
package statefulgoroutines

import (
	"math/rand"
	"sync"
	"sync/atomic"
)

// ReadOp is a request to read the value stored under Key. The goroutine
// that owns the state answers by sending the value on Resp.
type ReadOp struct {
	Key  int
	Resp chan int
}

// WriteOp is a request to store Val under Key. The goroutine that owns the
// state confirms by sending true on Resp.
type WriteOp struct {
	Key  int
	Val  int
	Resp chan bool
}

// StartStore starts a goroutine that owns a map[int]int - no other
// goroutine ever touches that map - and returns the two channels through
// which everybody else asks it to read and to write. Because only one
// goroutine accesses the state, no mutex is needed: the access is
// synchronised by the channels.
//
// The goroutine loops forever around a select:
//
//   - for a ReadOp from reads it sends the value stored under the key (0 if
//     there is none) on the Resp channel of the request;
//   - for a WriteOp from writes it stores the value and sends true on the
//     Resp channel of the request.
func StartStore() (reads chan<- ReadOp, writes chan<- WriteOp) {
	readOps := make(chan ReadOp)
	writeOps := make(chan WriteOp)

	go func() {
		state := map[int]int{}

		for {
			select {
			case read := <-readOps:
				v := state[read.Key]				
				read.Resp <- v
			case write := <-writeOps:
				state[write.Key] = write.Val
				write.Resp <- true
			}	
		}
	}()

	// TODO: make both channels, start the state-owning goroutine, return them.
	return readOps, writeOps
}

// Read asks the store behind the reads channel for the value under key and
// returns the answer: it builds a ReadOp with a fresh Resp channel, sends
// it, and waits for the response.
func Read(reads chan<- ReadOp, key int) int {
	// TODO: send a request, receive the response.
	v := make(chan int)

	reads <- ReadOp{
		Key: key,
		Resp: v,
	}
	
	return <-v
}

// Write asks the store behind the writes channel to store val under key
// and returns once the store has confirmed it.
func Write(writes chan<- WriteOp, key, val int) {
	// TODO: send a request, wait for the confirmation.
	v := make(chan bool)
	
	writes <- WriteOp{
		Key: key,
		Val: val,
		Resp: v,
	}

	<-v
}

// CountOps is the program from the page as a function, without the
// sleeping: it starts a store with StartStore, then `readers` goroutines
// that each do opsEach reads with Read, and `writers` goroutines that each
// do opsEach writes with Write (use any keys and values you like). Every
// completed operation is counted in one of two atomic counters. When all
// goroutines are finished (use a WaitGroup) it returns the two totals.
//
// Example: CountOps(10, 3, 20) returns 200, 60.
func CountOps(readers, writers, opsEach int) (readOps, writeOps uint64) {
	// TODO: combine the store with atomic counters and a WaitGroup.
	var wg sync.WaitGroup
	var reads atomic.Uint64
	var writes atomic.Uint64

	readCh, writesCh := StartStore()

	for range readers {
		wg.Go(func() {
			for range opsEach {
			Read(readCh, rand.Intn(5))
			reads.Add(1)
			}
		})	
	}

	for range writers {
		wg.Go(func() {
			for range opsEach {
				Write(writesCh, rand.Intn(5), rand.Intn(5))
				writes.Add(1)
			}
		})
	}

	wg.Wait()

	return reads.Load(), writes.Load()
}

// Counter is a counter that any number of goroutines may use at the same
// time - without a mutex and without sync/atomic. Its count is a local
// variable of a goroutine that NewCounter starts, and the methods talk to
// that goroutine through channels.

type CounterWriteOps struct {
	write chan bool	
}

type CounterReadOps struct {
	value chan int
}

type Counter struct {
	// TODO: add the channels that the methods need to reach the goroutine,
	// directly as fields of this struct. (The tests check that Counter has
	// channel fields and nothing from the packages sync and sync/atomic.)
	read chan CounterReadOps
	write chan CounterWriteOps
	done chan bool
	count int
}

// NewCounter returns a Counter at 0 and starts the goroutine that owns its
// count.
func NewCounter() *Counter {
	// TODO: make the channels and start the goroutine.
	read := make(chan CounterReadOps)
	write := make(chan CounterWriteOps)
	done := make(chan bool)
	counter := &Counter{read, write, done, 0}

	go func() {
		for {
			select {
			case r := <-read:
				r.value <- counter.count
			case w := <-write:
				counter.count++
				w.write <- true
			case <-done:
				close(read)
				close(write)
				close(done)
				return
			}
		}
	}()

	return counter
}

// Inc adds 1 to the counter. When Inc returns the increment has reached
// the owning goroutine, so a later call of Value includes it.
func (c *Counter) Inc() {
	// TODO
	done := make(chan bool)
	c.write <- CounterWriteOps{write: done}
	<-done
}

// Value returns the current count. As the count lives in another goroutine,
// Value has to ask for it and wait for the answer (remember ReadOp).
func (c *Counter) Value() int {
	// TODO
	v := make(chan int)
	c.read <- CounterReadOps{value: v}
	return <-v
}

// Close ends the goroutine of the counter. It is called once, when the
// counter is not needed any more; no other method is called after it.
func (c *Counter) Close() {
	// TODO: tell the goroutine to return, e.g. by closing a channel.
	c.done <- true
}
