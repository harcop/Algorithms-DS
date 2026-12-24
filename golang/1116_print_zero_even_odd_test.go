package leetcode

import (
	"strconv"
	"sync"
	"testing"
)

func TestZeroEvenOddPrint(t *testing.T) {
	zeroEvenOdd := NewZeroEvenOdd(5)
	var mu sync.Mutex
	output := ""
	printNumber := func(value int) {
		mu.Lock()
		output += strconv.Itoa(value)
		mu.Unlock()
	}
	var wait sync.WaitGroup
	wait.Add(3)
	go func() {
		defer wait.Done()
		zeroEvenOdd.Zero(printNumber)
	}()
	go func() {
		defer wait.Done()
		zeroEvenOdd.Even(printNumber)
	}()
	go func() {
		defer wait.Done()
		zeroEvenOdd.Odd(printNumber)
	}()
	wait.Wait()
	if output != "0102030405" {
		t.Fatalf("ZeroEvenOdd printed %q, want 0102030405", output)
	}
}
