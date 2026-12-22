//go:build race

package node

// The race detector slows big-integer math ~10x, so a 3-second real-time slot cannot fit a
// round. The same logic is covered under -race by the fake-clock tests.
const raceEnabled = true
