# Ubergang

[![License](https://img.shields.io/github/license/boivie/ubergang?style=for-the-badge)](LICENSE)
[![Release](https://img.shields.io/github/v/release/boivie/ubergang?style=for-the-badge)](https://github.com/boivie/ubergang/releases)
[![Container image](https://img.shields.io/badge/ghcr.io-boivie%2Fubergang-2496ED?style=for-the-badge&logo=docker)](https://github.com/boivie/ubergang/pkgs/container/ubergang)

Ubergang is a self-hosted, identity-aware proxy that secures your internal
services.

It acts as a single entry point for your homelab, exposing HTTP, SSH, and MQTT
services to the internet behind WebAuthn/Passkeys authentication.

Unlike complex enterprise solutions or simple Nginx setups, Ubergang is designed
to be the gateway you run at the edge of your private network. It combines a
reverse proxy, SSH gateway, and authentication server into a single Go binary
with an embedded database and zero external dependencies.

## Key Features

- **Identity Proxy**: Expose internal web services (Home Assistant, Grafana) to
  the internet, authenticated via WebAuthn/Passkeys.
- **SSH Gateway**: Access your internal servers via SSH from anywhere without a
  VPN.
- **MQTT Proxy**: Secure TLS entry point for IoT devices connecting to your
  internal MQTT broker.
- **Automatic TLS**: Built-in Let's Encrypt support with automatic certificate
  management.
- **Single Binary**: No external database or complex dependencies required.
- **Web UI**: Modern React frontend for configuration and management.
- **Public API**: Provision MQTT profiles and clients with scoped API keys. See
  [docs/public-api.md](docs/public-api.md).
- **Command-line client**: the same `ubergang` binary uses the public API from
  scripts, agents and the terminal. See [docs/cli.md](docs/cli.md).
- **Kiosk Sign-in**: Sign in devices without a keyboard, such as a wall-mounted
  tablet, by approving a code from your phone. Opt-in per backend, and the
  device can only access that backend.

## Quick Start

### Installation

#### Using Docker (Preferred)

The easiest way to run Ubergang. Images are available for both `amd64` and
`arm64` from the GitHub Container Registry.

```bash
docker run -p 8443:8443 -p 8080:8080 ghcr.io/boivie/ubergang:latest
```

Each release is tagged with its full version (`1.2.3`), its minor version
(`1.2`) and, from 1.0, its major version (`1`); `latest` is the newest final
release. Pin a version in production and see [CHANGELOG.md](CHANGELOG.md)
before upgrading.

#### From a Release

Each [release](https://github.com/boivie/ubergang/releases) has the `ubergang`
binary for Linux, macOS and Windows, on `amd64` and `arm64`. See
[docs/cli.md](docs/cli.md#installation).

#### From Source

If you prefer building it yourself:

```bash
# Clone the repository
git clone https://github.com/yourusername/ubergang.git
cd ubergang

# Build the frontend
cd web
npm install
npm run build
cd ..

# Build the server (bundles the frontend)
go mod download
go build -o ubergang .
```

### Configuration

You need to bootstrap the server to create the first admin account and set the
domain.

```bash
# Configure the server (interactive)
./ubergang configure

# Create a new administrator account (outputs a signin URL)
./ubergang account create

# Start the server
./ubergang serve
```

In the container image, `serve` is the entrypoint. To run another command,
replace it:

```bash
docker run --rm -it -v ubergang:/data --entrypoint /ubergang \
  ghcr.io/boivie/ubergang:latest account create --db /data/ubergang.db
```

## Contributing

Interested in contributing to Ubergang? Check out our [Contributing
Guide](CONTRIBUTING.md) for development setup, code style guidelines, and how to
submit changes.

## License

This project is licensed under [Apache License 2.0](LICENSE).
