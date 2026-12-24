package leetcode

import "sync"

// LeetCode #1117 - Building H2O
//
// Two hydrogen threads and one oxygen thread wait together, then all three leave before the next molecule starts.
type H2O struct {
	once     sync.Once
	hydrogen chan struct{}
	oxygen   chan struct{}
	mutex    sync.Mutex
	arrived  int
	release  chan struct{}
}

func NewH2O() *H2O {
	return &H2O{}
}

func (h *H2O) init() {
	h.once.Do(func() {
		h.hydrogen = make(chan struct{}, 2)
		h.oxygen = make(chan struct{}, 1)
		h.release = make(chan struct{})
		h.hydrogen <- struct{}{}
		h.hydrogen <- struct{}{}
		h.oxygen <- struct{}{}
	})
}

func (h *H2O) Hydrogen(releaseHydrogen func()) {
	h.init()
	<-h.hydrogen
	releaseHydrogen()
	h.bond()
}

func (h *H2O) Oxygen(releaseOxygen func()) {
	h.init()
	<-h.oxygen
	releaseOxygen()
	h.bond()
}

func (h *H2O) bond() {
	h.mutex.Lock()
	h.arrived++
	if h.arrived < 3 {
		wait := h.release
		h.mutex.Unlock()
		<-wait
		return
	}
	close(h.release)
	h.arrived = 0
	h.release = make(chan struct{})
	h.hydrogen <- struct{}{}
	h.hydrogen <- struct{}{}
	h.oxygen <- struct{}{}
	h.mutex.Unlock()
}
