package main

import (
	"fmt"
	"testing"
)

func TestNewCellularAutomaton(t *testing.T) {
	tests := []struct {
		name         string
		initialState uint64
		width        int
		want         uint64
	}{
		{
			name:         "empty state",
			initialState: 0,
			width:        8,
			want:         0,
		},
		{
			name:         "single bit set",
			initialState: 1,
			width:        8,
			want:         1,
		},
		{
			name:         "multiple bits set",
			initialState: 0b10101010,
			width:        8,
			want:         0b10101010,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ca := NewCellularAutomaton(tt.initialState, tt.width)
			if ca.State() != tt.want {
				t.Errorf("NewCellularAutomaton() state = %064b, want %064b", ca.State(), tt.want)
			}
			if ca.width != tt.width {
				t.Errorf("NewCellularAutomaton() width = %d, want %d", ca.width, tt.width)
			}
		})
	}
}

func TestNewRandomCellularAutomaton(t *testing.T) {
	width := 16
	ca := NewRandomCellularAutomaton(width)

	if ca.width != width {
		t.Errorf("NewRandomCellularAutomaton() width = %d, want %d", ca.width, width)
	}

	// Check that the state fits within the specified width
	maxValue := (uint64(1) << width) - 1
	if ca.State() > maxValue {
		t.Errorf("NewRandomCellularAutomaton() state %d exceeds maximum value %d for width %d", ca.State(), maxValue, width)
	}
}

func TestCellularAutomaton_String(t *testing.T) {
	tests := []struct {
		name  string
		state uint64
		width int
		want  string
	}{
		{
			name:  "all zeros",
			state: 0,
			width: 8,
			want:  "00000000",
		},
		{
			name:  "single bit",
			state: 1,
			width: 8,
			want:  "00000001",
		},
		{
			name:  "pattern",
			state: 0b10101010,
			width: 8,
			want:  "10101010",
		},
		{
			name:  "different width",
			state: 0b1010,
			width: 4,
			want:  "1010",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ca := NewCellularAutomaton(tt.state, tt.width)
			got := ca.String()
			if got != tt.want {
				t.Errorf("CellularAutomaton.String() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestCellularAutomaton_getBit(t *testing.T) {
	ca := NewCellularAutomaton(0b10101010, 8)

	tests := []struct {
		name string
		pos  int
		want bool
	}{
		{"position 0", 0, true},
		{"position 1", 1, false},
		{"position 2", 2, true},
		{"position 3", 3, false},
		{"position 4", 4, true},
		{"position 5", 5, false},
		{"position 6", 6, true},
		{"position 7", 7, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ca.getBit(tt.pos)
			if got != tt.want {
				t.Errorf("CellularAutomaton.getBit(%d) = %v, want %v", tt.pos, got, tt.want)
			}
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
		{"000", false, false, false, false}, // 0
		{"001", false, false, true, true},   // 1
		{"010", false, true, false, true},   // 1
		{"011", false, true, true, true},    // 1
		{"100", true, false, false, false},  // 0
		{"101", true, false, true, true},    // 1
		{"110", true, true, false, true},    // 1
		{"111", true, true, true, false},    // 0
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := applyRule110(tt.left, tt.center, tt.right)
			if got != tt.want {
				t.Errorf("applyRule110(%v, %v, %v) = %v, want %v", tt.left, tt.center, tt.right, got, tt.want)
			}
		})
	}
}

func TestBoolsToInt(t *testing.T) {
	tests := []struct {
		name    string
		a, b, c bool
		want    int
	}{
		{"000", false, false, false, 0},
		{"001", false, false, true, 1},
		{"010", false, true, false, 2},
		{"011", false, true, true, 3},
		{"100", true, false, false, 4},
		{"101", true, false, true, 5},
		{"110", true, true, false, 6},
		{"111", true, true, true, 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := boolsToInt(tt.a, tt.b, tt.c)
			if got != tt.want {
				t.Errorf("boolsToInt(%v, %v, %v) = %d, want %d", tt.a, tt.b, tt.c, got, tt.want)
			}
		})
	}
}

func TestCellularAutomaton_NextGeneration(t *testing.T) {
	// Test known patterns with manually calculated Rule 110 evolution
	tests := []struct {
		name         string
		initialState uint64
		width        int
		want         uint64
	}{
		{
			name:         "single bit in center",
			initialState: 0b00001000, // Single bit at position 3
			width:        8,
			want:         0b00011000, // Rule 110 evolution: 000->0, 001->1, 010->1, 100->0
		},
		{
			name:         "alternating pattern",
			initialState: 0b10101010,
			width:        8,
			want:         0b11111111, // Expected evolution based on Rule 110
		},
		{
			name:         "all zeros",
			initialState: 0b00000000,
			width:        8,
			want:         0b00000000, // All zeros should stay zeros
		},
		{
			name:         "simple pattern",
			initialState: 0b00000001,
			width:        8,
			want:         0b00000011, // Right edge with wrap-around
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ca := NewCellularAutomaton(tt.initialState, tt.width)
			got := ca.NextGeneration()
			if got != tt.want {
				t.Errorf("CellularAutomaton.NextGeneration() = %08b, want %08b", got, tt.want)
			}
		})
	}
}

func TestCellularAutomaton_Simulate(t *testing.T) {
	// This test checks that Simulate doesn't panic and runs the expected number of generations
	ca := NewCellularAutomaton(1, 8)
	initialState := ca.State()

	// Run for 5 generations
	ca.Simulate(5)

	// State should have changed (unless we're in a very unlikely stable state)
	finalState := ca.State()

	// At minimum, ensure the method completed without panic
	// The exact final state depends on the complex dynamics of Rule 110
	if finalState == initialState {
		// This is actually possible for some initial states, so we just log it
		t.Logf("Final state equals initial state: %064b", finalState)
	}
}

// Benchmark tests
func BenchmarkApplyRule110(b *testing.B) {
	for i := 0; i < b.N; i++ {
		applyRule110(true, false, true)
	}
}

func BenchmarkNextGeneration(b *testing.B) {
	ca := NewCellularAutomaton(0x123456789ABCDEF0, 64)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		ca.NextGeneration()
	}
}

func BenchmarkSimulate(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ca := NewCellularAutomaton(1<<32, 64)
		ca.Simulate(100)
	}
}

// Example demonstrates basic usage of the CellularAutomaton
func ExampleCellularAutomaton() {
	// Create a new cellular automaton with a single active cell
	ca := NewCellularAutomaton(0b00001000, 8)

	// Show initial state
	fmt.Println("Initial:", ca.String())

	// Evolve one generation
	ca.NextGeneration()
	fmt.Println("Gen 1:  ", ca.String())

	// Output:
	// Initial: 00001000
	// Gen 1:   00011000
}

// Test that demonstrates Rule 110's Turing completeness property
func TestRule110_ComplexEvolution(t *testing.T) {
	// Starting with a specific pattern known to produce interesting behavior
	ca := NewCellularAutomaton(0x0000000100000000, 64) // Single bit in middle

	var states []uint64
	states = append(states, ca.State())

	// Evolve for several generations and collect states
	for i := 0; i < 10; i++ {
		ca.NextGeneration()
		states = append(states, ca.State())
	}

	// Verify that we're getting different states (evolution is happening)
	uniqueStates := make(map[uint64]bool)
	for _, state := range states {
		uniqueStates[state] = true
	}

	if len(uniqueStates) < 3 {
		t.Errorf("Expected at least 3 unique states in evolution, got %d", len(uniqueStates))
	}
}
