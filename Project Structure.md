# Structure
This page was supposed to be the *contributing.md* page of the [original program](https://github.com/CodeOne45/vex-tui) however I will not be taking that many contributions on this fork given that this is a personal fork to attend to my needs of the original program, I am leaving some of the info here as guidance on the project structure only.

---

## Development Setup

```bash
# Clone your fork
git clone https://github.com/CodeOne45/vex-tui.git
cd vex-tui

# Add upstream remote
git remote add upstream https://github.com/vex-tui/vex-tui.git
# Install dependencies
go mod download

# Build
go build -o vex-tui .

# Run
./vex sample_data.csv
```

## Project Structure

```
vex/
├── main.go                 # Entry point
├── internal/               # Private application code
│   ├── app/               # Application logic
│   ├── loader/            # File operations
│   ├── theme/             # Theme management
│   └── ui/                # UI utilities
└── pkg/                   # Public packages
    └── models/            # Data models
```

## Coding Guidelines

### Go Style

- Follow [Effective Go](https://golang.org/doc/effective_go.html)
- Run `go fmt` before committing
- Run `go vet` to catch common mistakes
- Use meaningful variable and function names
- Add comments for exported functions

### Code Organization

- Keep functions small and focused
- Separate concerns (UI, logic, data)
- Use interfaces for testability
- Handle errors explicitly

### Testing

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run with race detector
go test -race ./...
```


