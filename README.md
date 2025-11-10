# hello-cli

A simple CLI application built with Go and Cobra that provides personalized greeting messages.

## Features

- Personalized greetings with custom names
- Built with [Cobra](https://github.com/spf13/cobra) CLI framework
- Git hooks managed with [Lefthook](https://github.com/evilmartians/lefthook)

## Installation

```bash
go install github.com/gioddiggi/hello-cli@latest
```

Or clone and build locally:

```bash
git clone https://github.com/gioddiggi/hello-cli.git
cd hello-cli
go build -o hello-cli
```

## Usage

Greet with default name:
```bash
hello-cli greet
# Output: Hello, world! 👋
```

Greet with custom name:
```bash
hello-cli greet --name John
# Output: Hello, John! 👋
```

Short flag:
```bash
hello-cli greet -n Jane
# Output: Hello, Jane! 👋
```

## Development

### Prerequisites

- Go 1.21 or higher
- golangci-lint for linting
- gitleaks for security scanning
- Node.js (for commitlint)

### Setup

1. Clone the repository
2. Install dependencies:
   ```bash
   go mod download
   ```
3. Install Lefthook hooks:
   ```bash
   lefthook install
   ```

### Running Tests

```bash
go test ./...
```

### Code Quality

Format code:
```bash
go fmt ./...
```

Run linter:
```bash
golangci-lint run ./...
```

## Contributing

Please read [CONTRIBUTING.md](CONTRIBUTING.md) for details on our code of conduct and the process for submitting pull requests.

## License

This project is licensed under the MIT License.
