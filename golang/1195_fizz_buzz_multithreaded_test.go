package leetcode

import (
	"strconv"
	"sync"
	"testing"
)

func TestFizzBuzzMultithreadedExamples(t *testing.T) {
	cases := []struct {
		n    int
		want []string
	}{
		{15, []string{"1", "2", "fizz", "4", "buzz", "fizz", "7", "8", "fizz", "buzz", "11", "fizz", "13", "14", "fizzbuzz"}},
		{5, []string{"1", "2", "fizz", "4", "buzz"}},
		{1, []string{"1"}},
	}
	for _, c := range cases {
		fizzBuzz := NewFizzBuzz(c.n)
		var mu sync.Mutex
		output := []string{}
		record := func(token string) {
			mu.Lock()
			output = append(output, token)
			mu.Unlock()
		}
		var wait sync.WaitGroup
		for _, worker := range []func(){
			func() { fizzBuzz.Fizz(func() { record("fizz") }) },
			func() { fizzBuzz.Buzz(func() { record("buzz") }) },
			func() { fizzBuzz.FizzBuzz(func() { record("fizzbuzz") }) },
			func() { fizzBuzz.Number(func(value int) { record(strconv.Itoa(value)) }) },
		} {
			wait.Add(1)
			go func(worker func()) {
				defer wait.Done()
				worker()
			}(worker)
		}
		wait.Wait()
		if !sameOrderedStrings(output, c.want) {
			t.Fatalf("FizzBuzz(%d) printed %v, want %v", c.n, output, c.want)
		}
	}
}
