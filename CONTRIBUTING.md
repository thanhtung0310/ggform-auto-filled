# Contributing to Google Form Auto-Fill

Thank you for your interest in contributing to this project! This document provides guidelines and instructions for contributing.

## Code of Conduct

- Be respectful and inclusive
- Welcome newcomers and help them get started
- Focus on constructive feedback
- Respect differing viewpoints and experiences

## How Can I Contribute?

### Reporting Bugs

Before creating bug reports, please check existing issues to avoid duplicates. When creating a bug report, include:

- **Clear title and description**
- **Steps to reproduce** the problem
- **Expected behavior**
- **Actual behavior**
- **Environment details** (OS, Go version, etc.)
- **Log output** if relevant

**Example:**
```
Title: Form submission fails with status code 400

Description:
When submitting forms with special characters in text fields, 
the submission fails with HTTP 400 error.

Steps to Reproduce:
1. Create Excel file with text containing emojis
2. Run `make run`
3. Observe error in logs

Expected: Successful submission
Actual: HTTP 400 error

Environment:
- OS: macOS 14.0
- Go: 1.21.5
- Special characters: 😀👍

Log Output:
ERROR failed to submit response  error="unexpected status code: 400"
```

### Suggesting Enhancements

Enhancement suggestions are tracked as GitHub issues. When creating an enhancement suggestion, include:

- **Clear title and description**
- **Rationale** for the enhancement
- **Use cases** that would benefit
- **Possible implementation** approach
- **Examples** if applicable

### Pull Requests

1. **Fork the repository**
2. **Create a feature branch** (`git checkout -b feature/amazing-feature`)
3. **Make your changes**
4. **Add tests** for new functionality
5. **Ensure tests pass** (`make test`)
6. **Run linter** (`make lint`)
7. **Format code** (`make fmt`)
8. **Commit changes** with clear messages
9. **Push to branch** (`git push origin feature/amazing-feature`)
10. **Open a Pull Request**

## Development Setup

### Prerequisites

- Go 1.21 or higher
- Git
- Make (optional but recommended)

### Setup Steps

```bash
# Clone your fork
git clone https://github.com/YOUR_USERNAME/ggform-auto-filled.git
cd ggform-auto-filled

# Setup development environment
make setup

# Install development tools
make install-deps

# Run tests
make test

# Run linter
make lint
```

## Coding Guidelines

### Go Style Guide

Follow the official [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments) and these project-specific guidelines:

#### Naming Conventions

```go
// Variables: camelCase
var userName string
var cartItems []Item

// Functions: camelCase (unexported), PascalCase (exported)
func processData() {}
func ProcessData() {}

// Structs: PascalCase
type UserProfile struct {}

// Interfaces: PascalCase with I prefix
type IUserRepository interface {}

// Constants: UpperSnakeCase
const MAX_RETRY_COUNT = 3
const DEFAULT_TIMEOUT = 30
```

#### Code Organization

```go
// Order of elements in a file:
// 1. Package declaration
// 2. Imports (standard library, then third-party, then local)
// 3. Constants
// 4. Variables
// 5. Types
// 6. Functions

package example

import (
    "context"
    "fmt"
    
    "github.com/external/package"
    
    "github.com/vmo/ggform-auto-filled/internal/config"
)

const (
    DefaultMaxRetries = 3
)

type Service struct {
    // fields
}

func NewService() *Service {
    // implementation
}
```

#### Comments

```go
// Package comments for package documentation
// Exported functions, types, and methods must have comments

// NewReader creates a new Excel reader instance.
// It validates the file path but does not open the file until Read is called.
func NewReader(filePath string) *Reader {
    return &Reader{filePath: filePath}
}

// ReadAnswers reads all answers from the specified Excel sheet.
// Returns a slice of maps where keys are column names and values are cell contents.
// Returns error if the file cannot be read or the sheet doesn't exist.
func (r *Reader) ReadAnswers(sheetName string) ([]map[string]string, error) {
    // implementation
}
```

#### Error Handling

```go
// Always check errors
result, err := doSomething()
if err != nil {
    return fmt.Errorf("failed to do something: %w", err)
}

// Use custom error types when appropriate
type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation error on field %s: %s", e.Field, e.Message)
}

// Wrap errors with context
if err := validateInput(input); err != nil {
    return fmt.Errorf("input validation failed: %w", err)
}
```

### Testing Guidelines

#### Test Structure

```go
package example

import (
    "testing"
    
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestFunctionName(t *testing.T) {
    // Setup
    input := "test"
    expected := "result"
    
    // Execute
    result, err := FunctionName(input)
    
    // Assert
    require.NoError(t, err)
    assert.Equal(t, expected, result)
}
```

#### Table-Driven Tests

```go
func TestValidation(t *testing.T) {
    tests := []struct {
        name      string
        input     string
        wantErr   bool
        errMsg    string
    }{
        {
            name:    "valid input",
            input:   "valid",
            wantErr: false,
        },
        {
            name:    "empty input",
            input:   "",
            wantErr: true,
            errMsg:  "input cannot be empty",
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := Validate(tt.input)
            if tt.wantErr {
                assert.Error(t, err)
                assert.Contains(t, err.Error(), tt.errMsg)
            } else {
                assert.NoError(t, err)
            }
        })
    }
}
```

#### Test Coverage

- Aim for at least 80% code coverage
- Test both success and error cases
- Test edge cases and boundary conditions
- Use mocks for external dependencies

### Commit Messages

Follow the [Conventional Commits](https://www.conventionalcommits.org/) specification:

```
<type>(<scope>): <subject>

<body>

<footer>
```

**Types:**
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `style`: Code style changes (formatting, etc.)
- `refactor`: Code refactoring
- `test`: Adding or updating tests
- `chore`: Maintenance tasks

**Examples:**
```
feat(excel): add support for CSV files

Added CSV reading capability using encoding/csv package.
Maintains backward compatibility with existing Excel format.

Closes #123
```

```
fix(form): handle special characters in submissions

URL-encode form data to properly handle special characters
including emojis and non-ASCII text.

Fixes #456
```

## Project Structure

```
ggform-auto-filled/
├── cmd/                    # Application entrypoints
│   └── main.go
├── internal/               # Private application code
│   ├── config/            # Configuration management
│   ├── excel/             # Excel reading logic
│   └── form/              # Form submission logic
├── data/                  # Data and templates
├── docs/                  # Documentation
├── .github/               # GitHub specific files
│   └── workflows/         # CI/CD workflows
├── go.mod                 # Go module definition
├── go.sum                 # Go module checksums
├── Makefile              # Build and development tasks
└── README.md             # Project overview
```

## Adding New Features

### Example: Adding CSV Support

1. **Create the feature branch**
   ```bash
   git checkout -b feat/csv-support
   ```

2. **Add the implementation**
   ```go
   // internal/csv/reader.go
   package csv
   
   type Reader struct {
       filePath string
   }
   
   func NewReader(filePath string) *Reader {
       return &Reader{filePath: filePath}
   }
   
   func (r *Reader) ReadAnswers() ([]map[string]string, error) {
       // implementation
   }
   ```

3. **Add tests**
   ```go
   // internal/csv/reader_test.go
   package csv
   
   import "testing"
   
   func TestReader_ReadAnswers(t *testing.T) {
       // test implementation
   }
   ```

4. **Update documentation**
   - Update README.md
   - Add usage examples
   - Update CHANGELOG.md

5. **Run quality checks**
   ```bash
   make test
   make lint
   make fmt
   ```

6. **Commit and push**
   ```bash
   git add .
   git commit -m "feat(csv): add CSV file reading support"
   git push origin feat/csv-support
   ```

7. **Create Pull Request**

## Documentation

### Code Documentation

- All exported functions, types, and methods must have GoDoc comments
- Comments should explain **what** and **why**, not **how**
- Include usage examples for complex functions

### User Documentation

When adding features, update:
- README.md
- Relevant guides in docs/
- CHANGELOG.md
- Example files

## Testing

### Running Tests

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run specific package tests
go test -v ./internal/excel/...

# Run specific test
go test -v ./internal/excel -run TestReader_ReadAnswers
```

### Writing Tests

- Test files should be named `*_test.go`
- Test functions should start with `Test`
- Use table-driven tests for multiple cases
- Use `testify/assert` and `testify/require` for assertions
- Create temporary files/directories using `t.TempDir()`

## Pull Request Process

1. **Update documentation** for any user-facing changes
2. **Add tests** for new functionality
3. **Ensure CI passes** - all tests and linting must pass
4. **Update CHANGELOG.md** with your changes
5. **Request review** from maintainers
6. **Address feedback** promptly and professionally
7. **Squash commits** if requested before merge

### PR Checklist

- [ ] Tests added/updated
- [ ] Documentation updated
- [ ] CHANGELOG.md updated
- [ ] Code formatted (`make fmt`)
- [ ] Linting passes (`make lint`)
- [ ] All tests pass (`make test`)
- [ ] Commit messages follow convention
- [ ] PR description is clear and complete

## Questions?

Don't hesitate to ask questions:
- Open an issue for general questions
- Comment on specific issues/PRs for related questions
- Reach out to maintainers

## Recognition

Contributors will be recognized in:
- README.md Contributors section
- Release notes
- CHANGELOG.md

Thank you for contributing! 🎉
