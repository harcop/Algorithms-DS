package leetcode

import (
	"sync"
	"testing"
)

func TestH2OBuild(t *testing.T) {
	water := NewH2O()
	var mu sync.Mutex
	output := ""
	var wait sync.WaitGroup
	start := func(kind byte) {
		wait.Add(1)
		go func() {
			defer wait.Done()
			release := func() {
				mu.Lock()
				output += string(kind)
				mu.Unlock()
			}
			if kind == 'H' {
				water.Hydrogen(release)
				return
			}
			water.Oxygen(release)
		}()
	}
	for _, kind := range []byte("OOHHHH") {
		start(kind)
	}
	wait.Wait()
	if !validWater(output) {
		t.Fatalf("H2O printed %q, want groups of two H and one O", output)
	}
}

func validWater(output string) bool {
	if len(output)%3 != 0 {
		return false
	}
	for i := 0; i < len(output); i += 3 {
		hydrogen, oxygen := 0, 0
		for _, atom := range output[i : i+3] {
			if atom == 'H' {
				hydrogen++
				continue
			}
			if atom == 'O' {
				oxygen++
			}
		}
		if hydrogen != 2 || oxygen != 1 {
			return false
		}
	}
	return true
}
