package main

import "time"

type byteCounters struct { recv, sent uint64 }

type counterSampler struct {
	previous map[string]byteCounters
	lastTime time.Time
	totalRecv, totalSent uint64
}

func safeDelta(current, previous uint64) uint64 {
	if current < previous { return 0 }
	return current - previous
}

// Compare only interfaces present in both samples, so adapter additions and
// removals do not inject historical traffic or unsigned underflow.
func (s *counterSampler) update(current map[string]byteCounters, now time.Time) (float64, float64) {
	if s.previous == nil {
		s.previous, s.lastTime = current, now
		return 0, 0
	}
	elapsed := now.Sub(s.lastTime).Seconds()
	if elapsed <= 0 { return 0, 0 }
	var recv, sent uint64
	for name, c := range current {
		if old, exists := s.previous[name]; exists {
			recv += safeDelta(c.recv, old.recv)
			sent += safeDelta(c.sent, old.sent)
		}
	}
	s.totalRecv += recv
	s.totalSent += sent
	s.previous, s.lastTime = current, now
	return float64(recv)/elapsed, float64(sent)/elapsed
}
