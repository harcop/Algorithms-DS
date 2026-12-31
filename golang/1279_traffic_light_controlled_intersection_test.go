package leetcode

import (
	"sync"
	"testing"
)

func TestTrafficLightExample(t *testing.T) {
	light := NewTrafficLight()
	events := []string{}
	cross := func(carId, roadId, direction int) {
		light.CarArrived(carId, roadId, direction, func() {
			if roadId == 1 {
				events = append(events, "A green")
				return
			}
			events = append(events, "B green")
		}, func() {
			events = append(events, "crossed")
		})
	}
	cross(1, 1, 2)
	cross(3, 1, 1)
	cross(5, 1, 2)
	cross(2, 2, 4)
	cross(4, 2, 3)
	want := []string{"crossed", "crossed", "crossed", "B green", "crossed", "crossed"}
	if !sameOrderedStrings(events, want) {
		t.Fatalf("TrafficLight events = %v, want %v", events, want)
	}
}

func TestTrafficLightConcurrent(t *testing.T) {
	light := NewTrafficLight()
	var mu sync.Mutex
	crossing := 0
	overlap := false
	var wait sync.WaitGroup
	for i := 0; i < 20; i++ {
		wait.Add(1)
		go func(carId int) {
			defer wait.Done()
			roadId := 1 + carId%2
			light.CarArrived(carId, roadId, 1, func() {}, func() {
				mu.Lock()
				crossing++
				if crossing > 1 {
					overlap = true
				}
				mu.Unlock()
				mu.Lock()
				crossing--
				mu.Unlock()
			})
		}(i)
	}
	wait.Wait()
	if overlap {
		t.Fatal("two cars crossed the intersection together")
	}
}
