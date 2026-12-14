package main

import (
	"runtime"
	"time"
)

func newCPUMeter() *cpuMeter {
	m := &cpuMeter{at: time.Now()}
	m.used, _ = processCPU()
	return m
}

// sample returns the whole Veyra process's CPU use since the previous call,
// as a percentage of all logical processors.
func (m *cpuMeter) sample() (float64, bool) {
	used, ok := processCPU()
	now := time.Now()
	if !ok || now.Sub(m.at) <= 0 {
		return 0, false
	}
	p := 100 * float64(used-m.used) / float64(now.Sub(m.at)) / float64(runtime.NumCPU())
	m.at, m.used = now, used
	return p, true
}
