package main

import (
	// "sync"
)

type RingBufferChannel struct{
	circularQueue chan int8
	maxSize int8  
}

// func main(){
// 	rb := RingBufferChannel(10)
// 	var wg sync.WaitGroup
// 	for i:=1;i<=10;i++ {
// 		wg.Go(func() {
// 			rb.push(int8(i))
// 		})
// 	}

// 	wg.Wait()

	// log.Printf("%d", rb.GetSize())
	// rb.push(11)
	// log.Printf("%d", rb.GetSize())
	// rb.push(12)
	// rb.push(13)
	// log.Printf("%d", rb.GetSize())
	// rb.print()
	// rb.push(14)
	// rb.push(15)
	// rb.pop()
	// rb.print()
// }

func NewRingBufferChannel(maxSize int8) *RingBufferChannel {
	q := make(chan int8, maxSize)
	return &RingBufferChannel{
		circularQueue: q,
		maxSize: maxSize,
	}
}

func (rb *RingBufferChannel) push(value int8){
	if int8(len(rb.circularQueue)) == rb.maxSize { // Non atomic
		rb.pop()
	}
	rb.circularQueue<-value
}

func (rb *RingBufferChannel) pop() (value int8, wasEmpty bool){
	if len(rb.circularQueue) == 0 {
		return 0, true
	}

	return <-rb.circularQueue, false
}


