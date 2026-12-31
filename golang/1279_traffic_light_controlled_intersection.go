package leetcode

import "sync"

// LeetCode #1279 - Traffic Light Controlled Intersection
//
// One lock owns the intersection, and a car turns its road green only when the other road currently holds the light.
type TrafficLight struct {
	mu    sync.Mutex
	green int
}

func NewTrafficLight() *TrafficLight {
	return &TrafficLight{green: 1}
}

func (t *TrafficLight) CarArrived(carId int, roadId int, direction int, turnGreen, crossCar func()) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.green != roadId {
		turnGreen()
		t.green = roadId
	}
	crossCar()
}
