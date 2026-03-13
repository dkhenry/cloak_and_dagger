# Keycloak Benchmark CLI

A command-line tool for benchmarking Keycloak performance, written in Go and managed with Nix.

## Prerequisites

- Nix (with flakes enabled)
- Docker (required for running integration tests via Testcontainers)

## Getting Started

### Development Shell

To enter the development environment with all required tools (Go, linters, etc.):

```bash
nix develop
```

### Building

To build the project:

```bash
nix build
```

This will produce a statically linked binary in `result/bin/benchmark`.

## Usage

The CLI provides several commands:

### Run a Benchmark

```bash
./result/bin/benchmark run \
  --url http://localhost:8080 \
  --username admin \
  --password admin \
  --load 10 \
  --concurrency 10 \
  --rate 100 \
  --duration 1m \
  --output benchmark-result.json
```

**Note:** The target Keycloak instance must have health and metrics endpoints enabled (`--metrics-enabled=true --health-enabled=true`).

### View a Report

To view a human-readable summary of a past run:

```bash
./result/bin/benchmark report benchmark-result.json
```

### Compare Runs

To compare two benchmark results:

```bash
./result/bin/benchmark compare result1.json result2.json
```

### Check Version

```bash
./result/bin/benchmark version
```

## Testing

To run the unit tests:

```bash
go test -v -short ./...
```

To run the integration tests (requires Docker):

```bash
go test -v ./test/integration/...
```

You can also run the flake checks which will verify formatting and run tests:

```bash
nix flake check
```
