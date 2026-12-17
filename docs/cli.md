# Command-line client

The `ubergang` binary, which runs the server with `ubergang serve`, is also a
command-line client for Ubergang's [public API](public-api.md), for people as
well as scripts and agents. The client commands are described here.

## Installation

Download the archive for your platform from the
[releases](https://github.com/boivie/ubergang/releases). There are builds for
Linux, macOS and Windows, on `amd64` and `arm64`.

```sh
VERSION=0.1.0
PLATFORM=linux_amd64 # or linux_arm64, darwin_amd64, darwin_arm64
BASE=https://github.com/boivie/ubergang/releases/download/v$VERSION

curl -fsSLO "$BASE/ubergang_${VERSION}_$PLATFORM.tar.gz"
tar -xzf "ubergang_${VERSION}_$PLATFORM.tar.gz" ubergang
sudo install ubergang /usr/local/bin/
```

Each archive has a signed build provenance attestation, which proves that it
was built by this repository's release workflow:

```sh
gh attestation verify "ubergang_${VERSION}_$PLATFORM.tar.gz" --repo boivie/ubergang
```

To build it from source instead, see the [README](../README.md#from-source).

The container image has it too, though its entrypoint is `ubergang serve`:

```sh
docker run --rm -e UBERGANG_URL -e UBERGANG_API_KEY --entrypoint /ubergang \
  ghcr.io/boivie/ubergang:latest mqtt profiles list
```

## Authentication

`ubergang` uses an API key, created under **Users → API keys** in the web UI. Its
scope decides what `ubergang` can do; see [scopes](public-api.md#scopes).

Either save the server's URL and the key with `ubergang login`, which prompts for
the key and checks that it works:

```sh
ubergang login https://admin.example.com
```

Or set them in the environment, which is better suited for scripts and agents:

| Variable           | Meaning                                               |
| ------------------ | ----------------------------------------------------- |
| `UBERGANG_URL`     | The admin host, such as `https://admin.example.com`   |
| `UBERGANG_API_KEY` | The API key                                           |
| `UBERGANG_CONFIG`  | Config file, default `~/.config/ubergang/config.yaml` |

The `--url` flag takes precedence over `UBERGANG_URL`, and the environment
takes precedence over the config file. A key in the config file is only sent
to the server it was saved for, and keys are never sent over plain `http`,
except to `localhost`.

`ubergang logout` removes the config file. To revoke a key, delete it in the web
UI.

## Commands

```txt
ubergang login [url]
ubergang logout
ubergang version

ubergang backup <file>

ubergang mqtt profiles list
ubergang mqtt profiles get <id>
ubergang mqtt profiles create <id> [--publish TOPIC]... [--subscribe TOPIC]...
ubergang mqtt profiles update <id> [--publish TOPIC]... [--subscribe TOPIC]...
                                [--clear-publish] [--clear-subscribe]
ubergang mqtt profiles delete <id>

ubergang mqtt clients list
ubergang mqtt clients get <id>
ubergang mqtt clients create <id> --profile PROFILE PASSWORD [--value K=V]...
ubergang mqtt clients update <id> [--profile PROFILE] [PASSWORD]
                               [--value K=V]... [--clear-values]
ubergang mqtt clients delete <id>
```

`PASSWORD` is one of `--password-stdin`, `--generate-password` or
`--password <password>`. Prefer the first two, as other local users can see
command-line arguments.

In `update`, flags that aren't given leave things unchanged. The given topics
replace a profile's topics, and the given values replace all of a client's
values. Run `ubergang <command> --help` for details.

`backup` needs a key with the `admin` scope. It writes to `<file>`, or to
stdout if it's `-`. The file is created with mode `0600` and is only replaced
once the download has completed, so it's safe to run from cron:

```sh
ubergang backup "/var/backups/ubergang-$(date +%F).db"
```

### Example

```sh
ubergang mqtt profiles create sensors --publish 'sensors/$ID/#'
ubergang mqtt clients create dev-1 --profile sensors --generate-password \
  --value room=kitchen
```

## Scripting

- `-o json` prints the API's JSON objects, as documented in the
  [public API](public-api.md). `list` prints the API's list response, such as
  `{"clients": [...]}`, and `delete` prints nothing.
- Errors are printed to stderr. With `-o json`, they have the API's error
  shape, `{"error": {"code": "...", "message": "..."}}`, where `code` is one of
  the API's error codes, `usage` or `error`.
- The client never prompts, except for the key in `ubergang login` when stdin
  is a terminal. Otherwise it reads the key from stdin.

The exit code tells what went wrong:

| Code | Meaning                                                     |
| ---- | ----------------------------------------------------------- |
| 0    | Success                                                     |
| 1    | Other errors, such as a network error or an invalid request |
| 2    | Invalid command-line usage                                  |
| 3    | Not found (`not_found`)                                     |
| 4    | Conflict (`conflict`), such as when it already exists       |
| 5    | Invalid key, or not allowed by its scope                    |

For example, to provision a device unless it already exists:

```sh
ubergang mqtt clients get dev-1 -o json >dev-1.json
status=$?
if [ "$status" -eq 3 ]; then
  ubergang mqtt clients create dev-1 --profile sensors --generate-password \
    -o json >dev-1.json || exit
elif [ "$status" -ne 0 ]; then
  exit "$status"
fi
PASSWORD=$(jq -r .password dev-1.json)
```
