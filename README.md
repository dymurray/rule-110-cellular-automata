# Rule 110 Cellular Automaton

A modern Go implementation of Rule 110, a one-dimensional binary cellular automaton that exhibits complex behavior and is known to be Turing complete.

## Features

- **Clean Architecture**: Modern Go code structure with proper separation of concerns
- **Configurable**: Command-line flags for customizing simulation parameters
- **Graceful Shutdown**: Context-aware execution with signal handling
- **Well-Tested**: Comprehensive test suite with benchmarks
- **Performance Optimized**: Efficient bitwise operations for state transitions

## Installation

```bash
git clone https://github.com/example/rule-110-cellular-automata
cd rule-110-cellular-automata
go build
```

## Usage

### Basic Usage

```bash
# Run with default settings (64 cells, 250 generations)
./rule-110-cellular-automata

# Custom configuration
./rule-110-cellular-automata -cells=32 -generations=100 -initial=128
```

### Command Line Options

- `-cells`: Number of cells in the automaton (1-64, default: 64)
- `-generations`: Number of generations to simulate (default: 250)
- `-initial`: Initial state as a 64-bit integer (default: 1)

### Examples

```bash
# Small automaton for quick visualization
./rule-110-cellular-automata -cells=16 -generations=20

# Start with a different initial pattern
./rule-110-cellular-automata -initial=0x8000000000000000

# Run a long simulation
./rule-110-cellular-automata -generations=1000
```

## Rule 110

Rule 110 is defined by the following transition rules:

| Current Pattern | Next State |
|----------------|------------|
| 111            | 0          |
| 110            | 1          |
| 101            | 1          |
| 100            | 0          |
| 011            | 1          |
| 010            | 1          |
| 001            | 1          |
| 000            | 0          |

This rule produces complex, non-repetitive patterns and has been proven to be capable of universal computation.

## Development

### Running Tests

```bash
# Run all tests
go test

# Run tests with coverage
go test -cover

# Run benchmarks
go test -bench=.

# Verbose output
go test -v
```

### Code Quality

```bash
# Format code
go fmt ./...

# Lint code (requires golangci-lint)
golangci-lint run

# Generate documentation
go doc -all
```

## Project Structure

```
.
├── main.go          # Main application code
├── main_test.go     # Comprehensive test suite
├── go.mod          # Go module definition
├── go.sum          # Go module checksums
└── README.md       # This file
```

## Performance

The implementation uses efficient bitwise operations for state transitions and can simulate thousands of generations quickly. Benchmarks are included to track performance characteristics.

## License

This project is released under the MIT License. See LICENSE file for details.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Add tests for new functionality
4. Ensure all tests pass
5. Submit a pull request

## References

- [Rule 110 on Wolfram MathWorld](https://mathworld.wolfram.com/Rule110.html)
- [Elementary Cellular Automaton](https://en.wikipedia.org/wiki/Elementary_cellular_automaton)
- [A New Kind of Science](https://www.wolframscience.com/) by Stephen Wolfram
