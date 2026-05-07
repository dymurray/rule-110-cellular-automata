// Package main implements Rule 110 cellular automaton simulation.
// Rule 110 is a one-dimensional cellular automaton rule discovered by Stephen Wolfram.
// It is known to be Turing complete and can perform universal computation.
package main

import (
	"fmt"
	"math/rand/v2"
)

const (
	// NumCells represents the number of cells in the automaton
	NumCells = 64
	// DefaultGenerations is the default number of generations to simulate
	DefaultGenerations = 250
)

// CellularAutomaton represents a Rule 110 cellular automaton
type CellularAutomaton struct {
	state       uint64
	generations int
}

// NewCellularAutomaton creates a new cellular automaton with initial state
func NewCellularAutomaton(initialState uint64) *CellularAutomaton {
	return &CellularAutomaton{
		state:       initialState,
		generations: 0,
	}
}

// NewRandomCellularAutomaton creates a new cellular automaton with random initial state
func NewRandomCellularAutomaton() *CellularAutomaton {
	return NewCellularAutomaton(rand.Uint64())
}

// State returns the current state of the automaton
func (ca *CellularAutomaton) State() uint64 {
	return ca.state
}

// Generations returns the number of generations simulated
func (ca *CellularAutomaton) Generations() int {
	return ca.generations
}

// NextGeneration computes and returns the next generation state
func (ca *CellularAutomaton) NextGeneration() uint64 {
	nextState := ca.state

	for i := NumCells - 1; i >= 0; i-- {
		left, middle, right := ca.getNeighborhood(i)
		newState := rule110(left, middle, right)

		if newState == 1 {
			nextState |= (1 << uint(i))
		} else {
			nextState &^= (1 << uint(i))
		}
	}

	ca.state = nextState
	ca.generations++
	return ca.state
}

// getNeighborhood returns the left, middle, and right cell values for position i
func (ca *CellularAutomaton) getNeighborhood(i int) (left, middle, right int) {
	middle = int((ca.state >> uint(i)) & 1)
	left = int((ca.state >> uint(i+1)) & 1)
	right = int((ca.state >> uint(i-1)) & 1)
	return left, middle, right
}

// rule110 implements Rule 110 cellular automaton logic
// Rule 110: 111->0, 110->1, 101->1, 100->0, 011->1, 010->1, 001->1, 000->0
func rule110(left, middle, right int) int {
	switch {
	case left == 1 && middle == 1 && right == 1: // 111
		return 0
	case left == 1 && middle == 1 && right == 0: // 110
		return 1
	case left == 1 && middle == 0 && right == 1: // 101
		return 1
	case left == 1 && middle == 0 && right == 0: // 100
		return 0
	case left == 0 && middle == 1 && right == 1: // 011
		return 1
	case left == 0 && middle == 1 && right == 0: // 010
		return 1
	case left == 0 && middle == 0 && right == 1: // 001
		return 1
	case left == 0 && middle == 0 && right == 0: // 000
		return 0
	default:
		return 0
	}
}

// String returns a string representation of the current state
func (ca *CellularAutomaton) String() string {
	return fmt.Sprintf("%064b", ca.state)
}

// Simulate runs the cellular automaton for the specified number of generations
func (ca *CellularAutomaton) Simulate(generations int) {
	for i := 0; i < generations; i++ {
		fmt.Println(ca)
		ca.NextGeneration()
	}
}

func main() {
	fmt.Println("Rule 110 Cellular Automaton Simulation")
	fmt.Println("======================================")

	// Initialize with a single active cell at position 0 (rightmost)
	automaton := NewCellularAutomaton(0x00000001)

	fmt.Printf("Initial state: %s\n", automaton)
	fmt.Println("\nSimulation:")

	automaton.Simulate(DefaultGenerations)
}
