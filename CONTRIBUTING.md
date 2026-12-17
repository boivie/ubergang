# Contributing to Ubergang

First off, thanks for taking the time to contribute!

All types of contributions are encouraged and valued. Whether you're fixing
bugs, adding features, improving documentation, or helping other users, your
contributions help make Ubergang better for the homelab community.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [How Can I Contribute?](#how-can-i-contribute)
- [Development Setup](#development-setup)
- [Project Structure](#project-structure)
- [Submitting Changes](#submitting-changes)
- [Releasing](#releasing)
- [Reporting Bugs](#reporting-bugs)
- [Suggesting Features](#suggesting-features)

## Code of Conduct

Be respectful, constructive, and collaborative. We're all here to build
something useful.

## How Can I Contribute?

### Ways to Help

- **Report bugs** - Found something broken? Let us know!
- **Suggest features** - Have an idea for making Ubergang better? Open an issue.
- **Improve documentation** - Help others understand and use Ubergang.
- **Write code** - Fix bugs, add features, or improve existing functionality.
- **Test and provide feedback** - Try out new features and report your
  experience.
- **Share your experience** - Write blog posts, create tutorials, or share on
  social media.

## Development Setup

Ubergang consists of a Go backend and a React frontend. For the best development
experience, run them separately.

### Prerequisites

- **Go 1.25+** - [Install Go](https://golang.org/doc/install)
- **Node.js v24++** and npm - [Install Node](https://nodejs.org/)
- **Git** - [Install Git](https://git-scm.com/)

### Clone and Setup

```bash
# Clone the repository
git clone https://github.com/yourusername/ubergang.git
cd ubergang

# Install Go dependencies
go mod download

# Install frontend dependencies
cd web
npm install
cd ..
```

### Running in Development Mode

#### Terminal 1: Frontend Development Server

```bash
cd web
npm run dev
```

This starts the Vite dev server with hot-reload on <http://localhost:5173>

#### Terminal 2: Backend Server

```bash
go run . serve --local-dev --verbose
```

The `--local-dev` flag configures the backend to work with the Vite dev server.

### Building for Production

```bash
# Build the frontend
cd web
npm run build
cd ..

# Build the complete server (includes bundled frontend)
go build -o ubergang .
```

### Running Tests

#### Unit Tests

```bash
# Run Go tests
go test ./...

# Run frontend linting
cd web
npm run lint
```

#### Integration Tests

In one terminal:

```bash
go run . serve --test-mode --local-dev --db=test.db --verbose
```

In another terminal:

```bash
cd e2e
npm install
npm test
```

## Project Structure

```txt
ubergang/
├── server.go        # main, and the server commands
├── internal/cli/    # Command line, and the client for the public API
├── server/          # Go backend
│   ├── api/         # API interfaces
│   ├── auth/        # Authentication (WebAuthn, SSH)
│   ├── backends/    # Backend service management
│   ├── cert/        # TLS certificate management
│   ├── db/          # Database layer
│   ├── proxy/       # HTTP reverse proxy
│   ├── rest/        # REST API endpoints
│   ├── session/     # Session management
│   ├── ssh_server/  # SSH gateway implementation
│   └── wa/          # WebAuthn integration
├── web/             # React frontend (Vite + TypeScript)
└── protos/          # Protocol Buffer definitions
```

### General Guidelines

- **Security first**: This is an authentication proxy - security is paramount
  - Never log sensitive data (passwords, tokens, keys)
  - Always validate and sanitize input
- **Keep it simple**: Ubergang is designed for homelabs, not enterprises
  - Avoid over-engineering or adding unnecessary complexity
  - Prefer straightforward solutions over clever ones
- **No external dependencies**: One of Ubergang's core principles
  - Avoid adding dependencies that require external services

## Submitting Changes

### Pull Request Process

- **Fork the repository** and create a branch from `main`

```bash
git checkout -b feature/my-new-feature
```

- **Make your changes** following the code style guidelines

- **Test your changes** thoroughly

  - Run existing tests: `go test ./...`
  - Test manually with `--local-dev` mode
  - Verify the production build works

- **Commit your changes** with clear, descriptive messages

```bash
git commit -m "Add MQTT connection pooling for improved performance"
```

- **Push to your fork**

```bash
git push origin feature/my-new-feature
```

- **Open a Pull Request** with:
  - Clear title describing what the PR does
  - Description explaining why the change is needed
  - Any relevant issue numbers (e.g., "Fixes #123")
  - Screenshots for UI changes

NOTE: We don't allow merge commits. Rewrite your branch and amend your commits
after fixing code review comments. Your commits will be cherry-picked/rebased
onto the main branch.

## Releasing

Releases follow [Semantic Versioning](https://semver.org/), and every
notable change is recorded in [CHANGELOG.md](CHANGELOG.md), in the
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) format: add an entry
under `## [Unreleased]` in the pull request that makes the change.

To release, say version 1.2.0:

1. In a pull request, rename `## [Unreleased]` to `## [1.2.0] - YYYY-MM-DD`,
   add a new, empty `## [Unreleased]` above it, and update the links at the
   bottom of the file:

   ```markdown
   [Unreleased]: https://github.com/boivie/ubergang/compare/v1.2.0...HEAD
   [1.2.0]: https://github.com/boivie/ubergang/compare/v1.1.0...v1.2.0
   ```

2. Once it is merged, tag the merge commit and push the tag:

   ```bash
   git tag -a v1.2.0 -m "v1.2.0"
   git push origin v1.2.0
   ```

The tag runs `.github/workflows/release.yml`. It runs the CI checks, then:

- builds the `ubergang` binary, the server and its command-line client, for
  Linux, macOS and Windows with [GoReleaser](https://goreleaser.com) and
  publishes the archives and a checksum file as a GitHub release, whose notes
  are the version's section of `CHANGELOG.md`, and
- builds the container image for `amd64` and `arm64` and pushes it to
  `ghcr.io/boivie/ubergang`, tagged `1.2.0`, `1.2`, `1` and `latest`.

Both get signed build provenance attestations. The release fails, before
publishing anything, if `CHANGELOG.md` has no section for the version.

Tags with a suffix, such as `v1.2.0-rc.1`, are pre-releases: the GitHub
release is marked as one, the image is only tagged `1.2.0-rc.1`, and without
a changelog section the notes are generated from the merged pull requests.
0.x releases get no major-version image tag.

To test the workflow without publishing, run it by hand from the Actions tab
(Release → Run workflow) with a version: it checks and builds everything but
creates no release and pushes nothing. CI also builds the archives for every
pull request and uploads them as the `release-snapshot` artifact. To build them
locally:

```bash
goreleaser release --snapshot --clean
```

## Reporting Bugs

Found a bug? Please open an issue with:

- **Clear title** - Summarize the problem
- **Description** - What happened vs. what you expected
- **Steps to reproduce** - How can we recreate the issue?
- **Environment** - OS, Docker version, Ubergang version
- **Logs** - Include relevant log output (redact sensitive info!)
- **Configuration** - Share relevant config (redact secrets!)

## Suggesting Features

Have an idea? Open an issue with:

- **Use case** - What problem does this solve for homelab users?
- **Proposed solution** - How do you envision it working?
- **Alternatives** - What other approaches did you consider?
- **Scope** - Is this a small enhancement or major feature?

Remember: Ubergang is focused on being a simple, secure gateway for homelabs.
Features should align with this goal.

## Questions?

If you have questions about contributing, feel free to:

- Open a discussion issue
- Ask in your pull request
- Check existing issues for similar questions

Thank you for contributing to Ubergang!
