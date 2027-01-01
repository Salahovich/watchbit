package usage

import (
	"syscall"
	"testing"
	"unsafe"
)

// grow uses so much of the stack that Go has to move it.
func grow(depth int) byte {
	var space [1024]byte
	if depth > 0 {
		space[depth] = grow(depth - 1)
	}
	return space[depth/2]
}

// Windows writes its answer to a place that it got before. That place must still be the right one.
func TestAnswersSurviveAMovingStack(t *testing.T) {
	const slot, answer = 6, 42
	o := &object{table: &[32]uintptr{}}
	o.table[slot] = syscall.NewCallback(func(_ uintptr, to uintptr) uintptr {
		grow(200)
		**(**uint64)(unsafe.Pointer(&to)) = answer
		return 0
	})
	got := make(chan uint64)
	// A new goroutine has a small stack.
	go func() { got <- o.number(slot) }()
	if value := <-got; value != answer {
		t.Errorf("the answer is %d, not %d", value, answer)
	}
}
