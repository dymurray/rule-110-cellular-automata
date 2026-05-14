// Package main implements a Rule 110 elementary cellular automaton simulator.
// Rule 110 is a one-dimensional binary cellular automaton where each cell's
// next state depends on its current state and its two neighbors.
package main

import (
	"fmt"
	"math/rand/v2"
)

// CellCount represents the number of cells in the automaton.
const CellCount = 64

// DefaultGenerations is the default number of generations to simulate.
const DefaultGenerations = 250

// CellularAutomaton represents a Rule 110 cellular automaton.
type CellularAutomaton struct {
	state uint64
	width int
}

// NewCellularAutomaton creates a new cellular automaton with the specified initial state.
func NewCellularAutomaton(initialState uint64, width int) *CellularAutomaton {
	return &CellularAutomaton{
		state: initialState,
		width: width,
	}
}

// NewRandomCellularAutomaton creates a new cellular automaton with a random initial state.
func NewRandomCellularAutomaton(width int) *CellularAutomaton {
	// Use the new math/rand/v2 package which doesn't require seeding
	initialState := rand.Uint64()
	// Mask to only use the specified width
	mask := (uint64(1) << width) - 1
	return &CellularAutomaton{
		state: initialState & mask,
		width: width,
	}
}

// State returns the current state of the automaton.
func (ca *CellularAutomaton) State() uint64 {
	return ca.state
}

// String returns a binary string representation of the current state.
func (ca *CellularAutomaton) String() string {
	format := fmt.Sprintf("%%0%db", ca.width)
	return fmt.Sprintf(format, ca.state)
}

// NextGeneration computes and returns the next generation state.
func (ca *CellularAutomaton) NextGeneration() uint64 {
	nextState := uint64(0)

	for i := 0; i < ca.width; i++ {
		// Get the three-cell neighborhood with wrap-around
		leftPos := (i - 1 + ca.width) % ca.width
		rightPos := (i + 1) % ca.width

		left := ca.getBit(leftPos)
		center := ca.getBit(i)
		right := ca.getBit(rightPos)

		// Apply Rule 110
		if applyRule110(left, center, right) {
			nextState |= (1 << (ca.width - 1 - i))
		}
	}

	ca.state = nextState
	return nextState
}

// getBit returns the bit at the specified position (0 = leftmost when printed).
func (ca *CellularAutomaton) getBit(pos int) bool {
	bitPos := ca.width - 1 - pos
	return (ca.state>>bitPos)&1 == 1
}

// applyRule110 applies Rule 110 to a three-cell neighborhood.
// Rule 110: 111->0, 110->1, 101->1, 100->0, 011->1, 010->1, 001->1, 000->0
func applyRule110(left, center, right bool) bool {
	// Rule 110 in binary: 01101110 (reading from 111 to 000)
	// More efficient lookup using bit operations instead of string comparison
	neighborhood := boolsToInt(left, center, right)

	// Rule 110: positions where the result is 1 are: 001, 010, 011, 101, 110
	rule110 := uint8(0b01101110) // Binary representation of rule 110
	return (rule110>>neighborhood)&1 == 1
}

// boolsToInt converts three boolean values to an integer (0-7).
func boolsToInt(a, b, c bool) int {
	result := 0
	if a {
		result |= 4
	}
	if b {
		result |= 2
	}
	if c {
		result |= 1
	}
	return result
}

// Simulate runs the cellular automaton for the specified number of generations.
func (ca *CellularAutomaton) Simulate(generations int) {
	fmt.Printf("Rule 110 Cellular Automaton Simulation (%d cells, %d generations)\n", ca.width, generations)
	fmt.Println("═══════════════════════════════════════════════════════════════════")

	// Print initial state
	fmt.Printf("Gen %3d: %s\n", 0, ca.String())

	// Simulate generations
	for gen := 1; gen <= generations; gen++ {
		ca.NextGeneration()
		fmt.Printf("Gen %3d: %s\n", gen, ca.String())
	}
}

func main() {
	// Initialize cellular automaton with a single active cell in the center
	initialState := uint64(1) << (CellCount / 2)
	ca := NewCellularAutomaton(initialState, CellCount)

	// Run simulation
	ca.Simulate(DefaultGenerations)
}
