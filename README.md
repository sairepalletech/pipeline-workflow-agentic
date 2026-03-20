# devtool

A complex, multi-purpose developer utility CLI written in Go.

[![Build](https://github.com/sairepalletech/pipeline-workflow-agentic/actions/workflows/build.yml/badge.svg)](https://github.com/sairepalletech/pipeline-workflow-agentic/actions/workflows/build.yml)

## Features

| Command  | Description                                              |
|----------|----------------------------------------------------------|
| `info`   | Display Go runtime & system information                  |
| `gen`    | Generate random passwords, UUIDs, hex strings, or bytes  |
| `hash`   | Compute SHA-256, SHA-512, or MD5 digests                 |
| `encode` | Base64 / hex encode and decode                           |
| `time`   | Display the current time in various formats & timezones  |

## Requirements

- Go 1.22 or later

## Build

```bash
go build -o devtool ./...
```

## Usage

```
devtool [command] [flags]

Available Commands:
  info    Display runtime and system information
  gen     Generate random passwords, UUIDs, or byte sequences
  hash    Compute SHA-256, SHA-512, or MD5 digests
  encode  Base64 and hex encode / decode strings
  time    Display the current time in various formats and timezones
  help    Help about any command

Flags:
  -h, --help      help for devtool
  -v, --version   version for devtool
```

### Examples

```bash
# System info
devtool info
devtool info --verbose

# Random password (32 chars)
devtool gen --type password --length 32

# Five UUIDs
devtool gen --type uuid --count 5

# Random hex string (64 chars)
devtool gen --type hex --length 64

# SHA-256 of a string
devtool hash --input "hello world"

# SHA-512 of a file
devtool hash --file ./go.mod --algo sha512

# Base64 encode
devtool encode --scheme base64 --input "hello world"

# Base64 decode
devtool encode --scheme base64 --input "aGVsbG8gd29ybGQ=" --decode

# Current time in RFC3339
devtool time

# All formats in a specific timezone
devtool time --all --tz "America/New_York"

# Custom format
devtool time --named custom --format "Jan 02, 2006 3:04:05 PM"
```

## CI Pipeline

The GitHub Actions workflow (`.github/workflows/build.yml`) builds the binary on:
- **Platforms**: Linux, macOS, Windows
- **Go versions**: 1.22, 1.23, 1.24

The workflow runs on every push and pull request and uploads build artifacts.
