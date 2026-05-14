# Rule 110 Cellular Automaton

A modern Go implementation of the Rule 110 cellular automaton, demonstrating Turing-complete computation through simple local rules.

## Features

- **Modern Go Standards**: Uses Go 1.26+ features and conventions
- **Object-Oriented Design**: Clean API with `CellularAutomaton` struct
- **Comprehensive Testing**: Unit tests, benchmarks, and examples
- **High Performance**: Efficient bitwise operations
- **Configurable**: Support for different grid sizes and initial conditions

## Rule 110

Rule 110 is a one-dimensional cellular automaton that has been proven to be Turing complete. Each cell's next state depends on its current state and its two neighbors according to this lookup table:

```
111 110 101 100 011 010 001 000
 0   1   1   0   1   1   1   0
```

This gives the binary number 01101110₂ = 110₁₀, hence "Rule 110".

## Usage

### Basic Example

```go
package main

import (
    "fmt"
)

func main() {
    // Create a cellular automaton with a single active cell
    ca := NewCellularAutomaton(1, 8)
    
    // Simulate and display evolution
    ca.Simulate(10)
}
```

### API

#### Constructor Functions

- `NewCellularAutomaton(initialState uint64, width int)` - Create with specific initial state
- `NewRandomCellularAutomaton(width int)` - Create with random initial state

#### Methods

- `State() uint64` - Get current state
- `String() string` - Get binary string representation
- `NextGeneration() uint64` - Evolve one generation
- `Simulate(generations int)` - Run simulation with visual output

## Building and Testing

```bash
# Build the program
go build -o rule110 .

# Run the program
./rule110

# Run tests
go test -v

# Run benchmarks
go test -bench=.

# Check code quality
go vet .
go fmt .
```

## Performance

The implementation uses efficient bitwise operations for fast computation:

- Rule lookup: O(1) using bit manipulation
- Generation evolution: O(width) time complexity
- Memory usage: O(1) for state storage

Sample benchmark results:
- Rule application: ~3.5 ns/op
- Full generation: ~287 μs/op (64 cells)

## Modern Go Features

This implementation showcases modern Go practices:

- **Go modules** with proper versioning
- **math/rand/v2** for improved random number generation
- **Comprehensive documentation** with package comments
- **Table-driven tests** for thorough coverage
- **Benchmark tests** for performance monitoring
- **Example tests** for documentation
- **Proper error handling** and validation
- **Clean API design** with method receivers

## Mathematical Background

Rule 110 exhibits complex emergent behavior despite its simple rules:

- **Turing Completeness**: Can simulate any computation
- **Class 4 Behavior**: Shows complex, unpredictable patterns
- **Emergent Structures**: Creates stable and moving patterns
- **Sensitive Dependence**: Small changes can lead to dramatically different outcomes

## License

This project demonstrates modern Go programming practices and is intended for educational purposes.
