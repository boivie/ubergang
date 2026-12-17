# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.97.0] - 2026-12-17

The first release made by the release workflow. Earlier versions, up to 0.96,
were only published as container images on Docker Hub, built by hand.

### Added

- Releases are made by GitHub Actions from a version tag: the `ubergang`
  binary for Linux, macOS and Windows as a GitHub release, and a multi-arch
  (`amd64`, `arm64`) container image, both with signed build provenance.
- A command-line client for the public API, in the same `ubergang` binary as
  the server. See [docs/cli.md](docs/cli.md).
- Kiosk sign-in, opt-in per backend, for devices without a keyboard.
- A public API, with scoped API keys, for provisioning MQTT profiles and
  clients, and for database backups with admin-scoped keys.
- CEL-based access rules for backends.
- Authentication to the upstream MQTT broker.
- `ubergang version`, and the version in the startup log.

### Changed

- **Breaking:** `ubergang` has commands. Run the server with `ubergang serve`
  (the container image's entrypoint), and use `ubergang configure` and
  `ubergang account create` instead of `--configure` and `--account`. A
  compose file that only passes flags to the image keeps working.
- The container image moved from Docker Hub (`boivie/ubergang`) to the GitHub
  Container Registry (`ghcr.io/boivie/ubergang`). Docker Hub gets no new
  versions.
- The SSH server is opt-in (`--ssh <port>`) and only accepts confirmed keys.
- The metrics port only serves `/metrics`.
- After signing in, you return to the whole original URL.

### Removed

- `ugcert`, which no longer worked with the server. There is, for now, no
  client to register or renew SSH keys for the SSH gateway.

### Fixed

- MQTT topics are matched per level instead of with unanchored regexes.
- A crash when the broker delivered a message to an MQTT client.

### Security

- The session is no longer put in redirect URLs or forwarded to backends.
- Client-supplied forwarding headers are no longer trusted.
- Passwordless sign-in challenges are stored instead of signed.
- MQTT client passwords are only shown to admins.

[Unreleased]: https://github.com/boivie/ubergang/compare/v0.97.0...HEAD
[0.97.0]: https://github.com/boivie/ubergang/commits/v0.97.0
