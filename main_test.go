package main

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewCellularAutomaton(t *testing.T) {
	tests := []struct {
		name         string
		numCells     int
		generations  int
		initialState uint64
		want         *CellularAutomaton
	}{
		{
			name:         "default configuration",
			numCells:     DefaultCells,
			generations:  DefaultGenerations,
			initialState: InitialState,
			want: &CellularAutomaton{
				numCells:     DefaultCells,
				generations:  DefaultGenerations,
				currentState: InitialState,
			},
		},
		{
			name:         "custom configuration",
			numCells:     32,
			generations:  100,
			initialState: 0x80000000,
			want: &CellularAutomaton{
				numCells:     32,
				generations:  100,
				currentState: 0x80000000,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewCellularAutomaton(tt.numCells, tt.generations, tt.initialState)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestApplyRule110(t *testing.T) {
	tests := []struct {
		name   string
		left   bool
		center bool
		right  bool
		want   bool
	}{
		{"111 -> 0", true, true, true, false},
		{"110 -> 1", true, true, false, true},
		{"101 -> 1", true, false, true, true},
		{"100 -> 0", true, false, false, false},
		{"011 -> 1", false, true, true, true},
		{"010 -> 1", false, true, false, true},
		{"001 -> 1", false, false, true, true},
		{"000 -> 0", false, false, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := applyRule110(tt.left, tt.center, tt.right)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestBoolsToInt(t *testing.T) {
	tests := []struct {
		name   string
		left   bool
		center bool
		right  bool
		want   int
	}{
		{"111", true, true, true, 7},
		{"110", true, true, false, 6},
		{"101", true, false, true, 5},
		{"100", true, false, false, 4},
		{"011", false, true, true, 3},
		{"010", false, true, false, 2},
		{"001", false, false, true, 1},
		{"000", false, false, false, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := boolsToInt(tt.left, tt.center, tt.right)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestCellularAutomaton_GetBit(t *testing.T) {
	ca := NewCellularAutomaton(8, 10, 0b10110001) // Binary: 10110001

	tests := []struct {
		name string
		pos  int
		want bool
	}{
		{"bit 0 (rightmost)", 7, true},
		{"bit 1", 6, false},
		{"bit 2", 5, false},
		{"bit 3", 4, false},
		{"bit 4", 3, true},
		{"bit 5", 2, true},
		{"bit 6", 1, false},
		{"bit 7 (leftmost)", 0, true},
		{"wrap around negative", -1, true}, // Should wrap to position 7
		{"wrap around positive", 8, true},  // Should wrap to position 0
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ca.getBit(tt.pos)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestCellularAutomaton_GenerateNext(t *testing.T) {
	tests := []struct {
		name         string
		numCells     int
		currentState uint64
		wantNext     uint64
	}{
		{
			name:         "single bit evolution",
			numCells:     8,
			currentState: 0b00000001, // Binary: 00000001
			wantNext:     0b00000011, // Expected next state based on Rule 110
		},
		{
			name:         "all zeros stays zero",
			numCells:     8,
			currentState: 0b00000000,
			wantNext:     0b00000000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ca := NewCellularAutomaton(tt.numCells, 1, tt.currentState)
			got := ca.generateNext()
			assert.Equal(t, tt.wantNext, got)
		})
	}
}

func TestCellularAutomaton_Run(t *testing.T) {
	t.Run("successful run", func(t *testing.T) {
		ca := NewCellularAutomaton(4, 3, 0b0001)
		ctx := context.Background()

		err := ca.Run(ctx)
		assert.NoError(t, err)
	})

	t.Run("context cancellation", func(t *testing.T) {
		ca := NewCellularAutomaton(64, 10000, 0b0001) // Many generations to ensure timeout
		ctx, cancel := context.WithCancel(context.Background())

		// Cancel context immediately
		cancel()

		err := ca.Run(ctx)
		assert.Error(t, err)
		assert.Equal(t, context.Canceled, err)
	})

	t.Run("context timeout", func(t *testing.T) {
		ca := NewCellularAutomaton(64, 10000, 0b0001) // Many generations to ensure timeout
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
		defer cancel()

		// Small delay to ensure timeout occurs
		time.Sleep(2 * time.Nanosecond)

		err := ca.Run(ctx)
		assert.Error(t, err)
		assert.Equal(t, context.DeadlineExceeded, err)
	})
}

// Benchmark tests for performance verification
func BenchmarkApplyRule110(b *testing.B) {
	for i := 0; i < b.N; i++ {
		applyRule110(true, false, true)
	}
}

func BenchmarkGenerateNext(b *testing.B) {
	ca := NewCellularAutomaton(64, 1, InitialState)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		ca.generateNext()
	}
}

func BenchmarkCellularAutomatonRun(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ca := NewCellularAutomaton(DefaultCells, 100, InitialState)
		ctx := context.Background()
		_ = ca.Run(ctx)
	}
}

// Example tests demonstrating usage
func ExampleNewCellularAutomaton() {
	// Create a cellular automaton with custom parameters
	ca := NewCellularAutomaton(8, 3, 0b00000001)
	fmt.Printf("Created automaton with %d cells\n", ca.numCells)

	// Output:
	// Created automaton with 8 cells
}

// Integration test simulating known Rule 110 behavior
func TestRule110KnownSequence(t *testing.T) {
	// Test the first few generations of Rule 110 with initial state 1
	ca := NewCellularAutomaton(8, 1, 0b00000001)

	// First generation should be: 00000001 -> 00000011
	nextState := ca.generateNext()
	expected := uint64(0b00000011)

	assert.Equal(t, expected, nextState, "First generation evolution failed")

	// Update state and test second generation
	ca.currentState = nextState
	nextState = ca.generateNext()
	expected = uint64(0b00000111)

	assert.Equal(t, expected, nextState, "Second generation evolution failed")
}

// Property-based test to ensure Rule 110 properties hold
func TestRule110Properties(t *testing.T) {
	t.Run("deterministic behavior", func(t *testing.T) {
		ca1 := NewCellularAutomaton(16, 1, 0b0000000000000001)
		ca2 := NewCellularAutomaton(16, 1, 0b0000000000000001)

		next1 := ca1.generateNext()
		next2 := ca2.generateNext()

		assert.Equal(t, next1, next2, "Rule 110 should be deterministic")
	})

	t.Run("boundary conditions", func(t *testing.T) {
		// Test that boundary wrapping works correctly
		ca := NewCellularAutomaton(4, 1, 0b1001) // Pattern that tests boundaries

		// Should not panic and should produce valid result
		require.NotPanics(t, func() {
			_ = ca.generateNext()
		})
	})
}
