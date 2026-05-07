// Package main implements a Rule 110 cellular automaton simulator.
// Rule 110 is a one-dimensional binary cellular automaton rule that exhibits
// complex behavior and is known to be Turing complete.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
)

// Constants for the cellular automaton configuration
const (
	// DefaultCells is the default number of cells in the automaton
	DefaultCells = 64
	// DefaultGenerations is the default number of generations to simulate
	DefaultGenerations = 250
	// InitialState is the default initial state (rightmost bit set)
	InitialState uint64 = 0x00000001
)

// CellularAutomaton represents a Rule 110 cellular automaton
type CellularAutomaton struct {
	numCells     int
	generations  int
	currentState uint64
}

// NewCellularAutomaton creates a new cellular automaton with the given parameters
func NewCellularAutomaton(numCells, generations int, initialState uint64) *CellularAutomaton {
	return &CellularAutomaton{
		numCells:     numCells,
		generations:  generations,
		currentState: initialState,
	}
}

// Run executes the cellular automaton simulation
func (ca *CellularAutomaton) Run(ctx context.Context) error {
	fmt.Println("Initializing Rule 110 cellular automaton...")

	for generation := 0; generation < ca.generations; generation++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			// Print current state as binary string
			formatStr := fmt.Sprintf("%%0%db", ca.numCells)
			fmt.Printf(formatStr+"\n", ca.currentState)

			// Generate next generation
			ca.currentState = ca.generateNext()
		}
	}

	return nil
}

// generateNext computes the next generation based on Rule 110
func (ca *CellularAutomaton) generateNext() uint64 {
	nextState := uint64(0)

	for i := 0; i < ca.numCells; i++ {
		// Get the three-cell neighborhood (left, center, right)
		left := ca.getBit(i - 1)
		center := ca.getBit(i)
		right := ca.getBit(i + 1)

		// Apply Rule 110 to determine the new state
		if applyRule110(left, center, right) {
			nextState |= (1 << (ca.numCells - 1 - i))
		}
	}

	return nextState
}

// getBit gets the bit at the given position, with periodic boundary conditions
func (ca *CellularAutomaton) getBit(pos int) bool {
	// Handle boundary conditions with wrapping
	if pos < 0 {
		pos = ca.numCells + pos
	} else if pos >= ca.numCells {
		pos = pos - ca.numCells
	}

	bitPos := ca.numCells - 1 - pos
	return (ca.currentState>>bitPos)&1 == 1
}

// applyRule110 implements the Rule 110 transition function
// Rule 110: 111→0, 110→1, 101→1, 100→0, 011→1, 010→1, 001→1, 000→0
func applyRule110(left, center, right bool) bool {
	// Convert booleans to a pattern for easier matching
	pattern := boolsToInt(left, center, right)

	// Rule 110 lookup table
	switch pattern {
	case 7: // 111
		return false
	case 6: // 110
		return true
	case 5: // 101
		return true
	case 4: // 100
		return false
	case 3: // 011
		return true
	case 2: // 010
		return true
	case 1: // 001
		return true
	case 0: // 000
		return false
	default:
		return false // Should never reach here
	}
}

// boolsToInt converts three boolean values to an integer pattern
func boolsToInt(left, center, right bool) int {
	result := 0
	if left {
		result += 4
	}
	if center {
		result += 2
	}
	if right {
		result += 1
	}
	return result
}

func main() {
	// Parse command line flags
	var (
		numCells     = flag.Int("cells", DefaultCells, "Number of cells in the automaton")
		generations  = flag.Int("generations", DefaultGenerations, "Number of generations to simulate")
		initialState = flag.Uint64("initial", InitialState, "Initial state as a 64-bit integer")
	)
	flag.Parse()

	// Validate inputs
	if *numCells <= 0 || *numCells > 64 {
		log.Fatal("Number of cells must be between 1 and 64")
	}
	if *generations <= 0 {
		log.Fatal("Number of generations must be positive")
	}

	// Create context for graceful shutdown
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// Create and run the cellular automaton
	automaton := NewCellularAutomaton(*numCells, *generations, *initialState)

	if err := automaton.Run(ctx); err != nil {
		if err == context.Canceled {
			fmt.Println("\nSimulation interrupted")
			os.Exit(0)
		}
		log.Fatalf("Error running simulation: %v", err)
	}
}
