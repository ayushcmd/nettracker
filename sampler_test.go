package main

import (
	"testing"
	"time"
)

func TestSampler(t *testing.T) {
	start := time.Unix(100, 0)
	var s counterSampler
	steps := []struct {
		name string
		at time.Duration
		counters map[string]byteCounters
		down, up float64
		recv, sent uint64
	}{
		{"initial baseline after failed read", 0, map[string]byteCounters{"wifi": {1000, 500}}, 0, 0, 0, 0},
		{"normal", time.Second, map[string]byteCounters{"wifi": {1200, 600}}, 200, 100, 200, 100},
		{"same timestamp ignored", time.Second, map[string]byteCounters{"wifi": {9000, 9000}}, 0, 0, 200, 100},
		{"reset and adapter added", 2*time.Second, map[string]byteCounters{"wifi": {100, 650}, "vpn": {90000, 90000}}, 0, 50, 200, 150},
		{"adapter removed and reset recovery", 3*time.Second, map[string]byteCounters{"wifi": {300, 700}}, 200, 50, 400, 200},
		{"unchanged across two seconds", 5*time.Second, map[string]byteCounters{"wifi": {300, 700}}, 0, 0, 400, 200},
		{"read failure gap", 7*time.Second, map[string]byteCounters{"wifi": {500, 740}}, 100, 20, 600, 240},
	}
	for _, step := range steps {
		t.Run(step.name, func(t *testing.T) {
			down, up := s.update(step.counters, start.Add(step.at))
			if down != step.down || up != step.up || s.totalRecv != step.recv || s.totalSent != step.sent {
				t.Fatalf("got rates %v/%v totals %v/%v; want %v/%v %v/%v", down, up, s.totalRecv, s.totalSent, step.down, step.up, step.recv, step.sent)
			}
		})
	}
}
