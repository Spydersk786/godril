package main

import (
	"log"
	"sync"
)

type RingBufferMutex struct{
	circularQueue []int8
	maxSize int8
	count int8
	head int8
	tail int8
	lock *sync.Mutex
}

func main(){
	rb := NewRingBufferMutex(10)
	var wg sync.WaitGroup
	for i:=1;i<=10;i++ {
		wg.Go(func() {
			rb.push(int8(i))
		})
	}

	for i:=1;i<=5;i++ {
		wg.Go(func() {
			rb.push(int8(10+i))
		})
	}

	for i:=1;i<=3;i++ {
		wg.Go(func() {
			rb.pop()
		})
	}

	for i:=1;i<=10;i++ {
		wg.Go(func() {
			rb.push(int8(20+i))
		})
	}

	wg.Wait()

	for i:=1;i<=10;i++ {
		v, _ := rb.pop()
		log.Printf("%d", v)
	}

}

func NewRingBufferMutex(maxSize int8) *RingBufferMutex {
	q := make([]int8, maxSize)
	return &RingBufferMutex{
		circularQueue: q,
		maxSize: maxSize,
		count: 0,
		head: 0,
		tail: 0,
		lock: &sync.Mutex{},
	}
}

func (rb *RingBufferMutex) push(value int8){
	rb.lock.Lock()
	defer rb.lock.Unlock()

	if(rb.count==rb.maxSize){
		rb.head=(rb.head+1)%rb.maxSize
	}else{
		rb.count++
	}
	
	rb.circularQueue[rb.tail]=value
	rb.tail=(rb.tail+1)%rb.maxSize
}

func (rb *RingBufferMutex) pop() (value int8, wasEmpty bool){
	rb.lock.Lock()
	defer rb.lock.Unlock()
	if(rb.count==0){
		rb.tail=0
		rb.head=0
		return 0, true
	}

	v := rb.circularQueue[rb.head]
	rb.head=(rb.head+1)%rb.maxSize
	rb.count--

	return v, false
}