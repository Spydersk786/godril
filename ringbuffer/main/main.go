// package main

// import (
// 	"log"
// 	"sync"
// )

// type RingBuffer struct{
// 	circularQueue []int8
// 	maxSize int8
// 	count int8
// 	head int8
// 	tail int8
// 	lock *sync.Mutex
// }

// func main(){
// 	rb := NewRingBuffer(10)
// 	var wg sync.WaitGroup
// 	for i:=1;i<=10;i++ {
// 		wg.Go(func() {
// 			rb.push(int8(i))
// 		})
// 	}

// 	for i:=1;i<=5;i++ {
// 		wg.Go(func() {
// 			rb.push(int8(10+i))
// 		})
// 	}

// 	for i:=1;i<=3;i++ {
// 		wg.Go(func() {
// 			rb.pop()
// 		})
// 	}

// 	for i:=1;i<=10;i++ {
// 		wg.Go(func() {
// 			rb.push(int8(20+i))
// 		})
// 	}

// 	wg.Wait()

// 	for i:=1;i<=10;i++ {
// 		v, _ := rb.pop()
// 		log.Printf("%d", v)
// 	}

// }

// func NewRingBuffer(maxSize int8) *RingBuffer {
// 	q := make([]int8, maxSize)
// 	return &RingBuffer{
// 		circularQueue: q,
// 		maxSize: maxSize,
// 		count: 0,
// 		head: 0,
// 		tail: 0,
// 		lock: &sync.Mutex{},
// 	}
// }

// func (rb *RingBuffer) push(value int8){
// 	rb.lock.Lock()
// 	defer rb.lock.Unlock()

// 	if(rb.count==rb.maxSize){
// 		rb.head=(rb.head+1)%rb.maxSize
// 	}else{
// 		rb.count++
// 	}
	
// 	rb.circularQueue[rb.tail]=value
// 	rb.tail=(rb.tail+1)%rb.maxSize
// }

// func (rb *RingBuffer) pop() (value int8, wasEmpty bool){
// 	rb.lock.Lock()
// 	defer rb.lock.Unlock()
// 	if(rb.count==0){
// 		rb.tail=0
// 		rb.head=0
// 		return 0, true
// 	}

// 	v := rb.circularQueue[rb.head]
// 	rb.head=(rb.head+1)%rb.maxSize
// 	rb.count--

// 	return v, false
// }



















package main

import (
	"sync"
)

type RingBuffer struct{
	circularQueue chan int8
	maxSize int8  
}

func main(){
	rb := NewRingBuffer(10)
	var wg sync.WaitGroup
	for i:=1;i<=10;i++ {
		wg.Go(func() {
			rb.push(int8(i))
		})
	}

	wg.Wait()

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
}

func NewRingBuffer(maxSize int8) *RingBuffer {
	q := make(chan int8, maxSize)
	return &RingBuffer{
		circularQueue: q,
		maxSize: maxSize,
	}
}

func (rb *RingBuffer) push(value int8){
	if int8(len(rb.circularQueue)) == rb.maxSize { // Non atomic
		rb.pop()
	}
	rb.circularQueue<-value
}

func (rb *RingBuffer) pop() (value int8, wasEmpty bool){
	if len(rb.circularQueue) == 0 {
		return 0, true
	}

	return <-rb.circularQueue, false
}

// func (rb *RingBuffer) print() {
// 	for len(rb.circularQueue) != 0 {
// 		value, _ := rb.pop()
// 		log.Printf("%d",value)
// 	}
// }

// func (rb *RingBuffer) GetSize() int8{
// 	return int8(len(rb.circularQueue))
// }

