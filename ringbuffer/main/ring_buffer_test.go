package main

import(
	"testing"
)


func TestBasicPushPop(t *testing.T){
	var rb *RingBufferMutex = NewRingBufferMutex(3)
	rb.push(10)
	rb.push(20)
	rb.push(30)
	rb.push(40)
	v1,_ := rb.pop()
	v2,_ := rb.pop()
	v3,_ := rb.pop()
	v4,isEmpty := rb.pop()

	if(v1!=20){
		t.Errorf("Failed, Got %d Expected %d", v1, 20)
	}
	if(v2!=30){
		t.Errorf("Failed, Got %d Expected %d", v2, 30)
	}
	if(v3!=40){
		t.Errorf("Failed, Got %d Expected %d", v3, 40)
	}
	if(v4!=0 || !isEmpty){
		t.Errorf("Failed, Got %d,%t Expected %d,%t", v4, isEmpty, 0, true)
	}
}

type Test struct{
	expectedOutput int8
	isEmpty bool
}

func TestRingBufferTableDriverPush(t *testing.T){
	var rb *RingBufferMutex = NewRingBufferMutex(4)
	var tests []Test

	for i:=2;i<=5;i++{
		tc := Test{
			expectedOutput: int8(i*10),
		}
		tests = append(tests, tc)
	}

	for i:=1;i<=5;i++{
		rb.push(int8(i*10))
	}

	if(len(rb.circularQueue)!=4){
		t.Errorf("Failed, Got Length of buffer %d Expected %d", len(rb.circularQueue), 4)
	}

	for i:=0;i<4;i++{
		v, _ := rb.pop()
		if(tests[i].expectedOutput!= v){
			t.Errorf("Failed, Got %d Expected %d", tests[i].expectedOutput, v)
		}
	}
}

func TestRingBufferTableDriverPop(t *testing.T){
	var rb *RingBufferMutex = NewRingBufferMutex(4)
	var tests []Test

	for i:=1;i<=5;i++{
		rb.push(int8(10*i))
	}

	for i:=2;i<=5;i++{
		tc := Test{
			expectedOutput: int8(10*i),
			isEmpty: false,
		}
		tests = append(tests, tc)
	}
	

	tc1 := Test{
		expectedOutput: 0,
		isEmpty: true,
	}

	tests = append(tests, tc1)

	for _, test:=range(tests){
		v, isEmpty := rb.pop()
		if(v != test.expectedOutput || isEmpty != test.isEmpty){
			t.Errorf(
				"Failed, Got %d,%t Expected %d,%t",
				 v, isEmpty, test.expectedOutput, test.isEmpty,
			)
		}
	}
}

func BenchmarkRing(b *testing.B){
	var rb *RingBufferMutex = NewRingBufferMutex(3)
	for i := 0; i < b.N; i++{
	// for b.Loop(){
		rb.push(10)
		rb.push(20)
		rb.push(30)
		rb.push(40)
		rb.pop()
		rb.pop()
		rb.pop()
		rb.pop()
	}
}