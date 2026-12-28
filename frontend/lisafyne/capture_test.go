package main

import "testing"

func TestMovementKeepsWhatIsLeft(t *testing.T) {
	var r movement
	x, y := 0, 0
	for range 30 {
		dx, dy := r.add(0.5, -0.25)
		x, y = x+dx, y+dy
	}
	if x != 15 || y != -7 {
		t.Errorf("moved %v, %v", x, y)
	}
}
