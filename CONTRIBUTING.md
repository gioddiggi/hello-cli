# Contributing to hello-cli

Thank you for considering contributing to hello-cli! We welcome contributions from everyone.

## Code of Conduct

Be respectful and considerate in all interactions. We're here to build something great together.

## How to Contribute

### Reporting Bugs

If you find a bug, please create an issue using the bug report template. Include:

- A clear description of the issue
- Steps to reproduce
- Expected vs actual behavior
- Your environment (OS, Go version)

### Suggesting Features

Feature requests are welcome! Please create an issue using the feature request template and describe:

- The problem you're trying to solve
- Your proposed solution
- Any alternatives you've considered

### Pull Requests

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes
4. Ensure all tests pass (`go test ./...`)
5. Ensure code is formatted (`go fmt ./...`)
6. Ensure linting passes (`golangci-lint run ./...`)
7. Commit your changes using conventional commits
8. Push to your fork (`git push origin feature/amazing-feature`)
9. Open a Pull Request

## Development Setup

1. Clone your fork:
   ```bash
   git clone https://github.com/YOUR_USERNAME/hello-cli.git
   cd hello-cli
   ```

2. Install dependencies:
   ```bash
   go mod download
   ```

3. Install Lefthook for git hooks:
   ```bash
   lefthook install
   ```

## Commit Message Guidelines

We use [Conventional Commits](https://www.conventionalcommits.org/). Format:

```
<type>(<scope>): <subject>

<body>

<footer>
```

Types:
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `style`: Code style changes (formatting, etc.)
- `refactor`: Code refactoring
- `test`: Adding or updating tests
- `chore`: Maintenance tasks

Example:
```
feat(greet): add support for multiple names

Allow users to greet multiple people at once by passing
multiple --name flags.

Closes #123
```

## Code Style

- Follow standard Go conventions
- Run `go fmt` before committing
- Ensure `golangci-lint` passes
- Write tests for new features
- Keep functions small and focused
- Add comments for exported functions

## Testing

- Write unit tests for new functionality
- Ensure all tests pass before submitting PR
- Aim for meaningful test coverage

Run tests:
```bash
go test ./...
```

Run tests with coverage:
```bash
go test -cover ./...
```

## Git Hooks

Lefthook runs automatically on:

**Pre-commit:**
- Code formatting (`go fmt`)
- Linting (`golangci-lint`)
- Tests (`go test`)
- Security scanning (`gitleaks`)

**Commit-msg:**
- Commit message validation (`commitlint`)

If hooks fail, fix the issues before committing.

## Questions?

Feel free to open an issue for any questions or clarifications.

Thank you for contributing! 🎉
