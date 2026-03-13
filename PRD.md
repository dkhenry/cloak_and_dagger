# Keycloak Benchmarking CLI - Product Requirements Document

## Product Summary
Build a Golang CLI application that benchmarks Keycloak through the REST API while capturing request performance and Keycloak resource usage over time. The tool must support reproducible development and builds through Nix Flakes, use Cobra for the CLI, use Bubble Tea for a live dashboard during benchmark runs, provision disposable Keycloak instances for integration testing with Testcontainers, and persist benchmark output to files for later comparison.

## Problem Statement
Teams need a repeatable way to measure how Keycloak behaves under controlled load while observing both API-level performance and server-side JVM resource utilization. The benchmark tool must make it easy to:

- Run benchmark workloads against Keycloak
- Observe latency and throughput during the run
- Observe Keycloak CPU and JVM memory behavior during the run
- Save benchmark output to files
- Compare results from multiple runs using a standard CLI workflow
- Run integration tests against disposable Keycloak instances

## Product Goals
- Provide a reproducible developer and CI workflow using Nix Flakes
- Provide a command-oriented CLI using Cobra
- Provide a passive, non-setup Bubble Tea dashboard during benchmark execution
- Benchmark only the approved Keycloak workflows:
  - login/logout
  - token refresh
  - user CRUD
  - client management
- Support load scaling up to:
  - 1000 concurrent users
  - 10000 requests per second
  - 1 hour benchmark duration
  - configurable ramp-up and ramp-down
- Monitor Keycloak as a Java application with JVM-aware metrics
- Support benchmarking against standalone Keycloak only
- Support integration testing using Docker and Testcontainers
- Save run results to files and compare them later with CLI commands

## Non-Goals
- No clustered Keycloak benchmarking in the initial version
- No distributed benchmark workers
- No support for service accounts or API keys
- No support for MFA flows
- No support for custom benchmark workflows outside the approved scope
- No network I/O monitoring
- No statistical significance testing
- No automated pass/fail benchmark policy engine
- No database-backed benchmark history store
- No automatic data retention or cleanup system
- No HTML, PDF, CSV, or web report UI in the initial version

## Users
- Performance engineers evaluating Keycloak changes
- Platform engineers validating Keycloak sizing and configuration
- Developers running local and CI benchmark validation against disposable Keycloak instances

## Primary Use Cases

### 1. Run a benchmark against a Keycloak server
The operator provides admin credentials, target URL, load inputs, and output file location. The CLI runs the benchmark, shows a live dashboard, and writes a result file.

### 2. Compare results from multiple runs
The operator provides two or more saved result files. The CLI prints a human-readable comparison of latency, RPS, CPU, and JVM memory behavior.

### 3. Validate the benchmark system itself with integration tests
The project provisions disposable Keycloak containers with Testcontainers and runs integration tests against them.

## Product Scope

### CLI Experience
- The default operator workflow is non-interactive.
- Cobra is the primary CLI interface.
- Bubble Tea is used only as a live dashboard during benchmark execution.
- Reporting and historical comparison remain standard Cobra commands.
- Credentials are accepted via command-line flags.
- Environment variable support is allowed for configuration plumbing, but the primary supported input is CLI flags.

### Benchmark Scope
The tool must benchmark only these workflows:
- user authentication: login and logout
- token refresh
- user CRUD operations
- client management

The tool must not benchmark any other Keycloak operations in the initial version.

### Load Model
The tool must support a primary load parameter and derived workload scaling. The implementation must use the load configuration to scale:
- concurrency
- request rate
- number of realms created for the run
- number of clients created for the run
- number of test users required by the workflows

The load system must also support:
- maximum concurrency up to 1000
- target request rate up to 10000 RPS
- duration up to 1 hour
- ramp-up and ramp-down periods

### Keycloak Deployment Assumptions
- Keycloak runs in Docker for test and local benchmark infrastructure
- Multiple Keycloak instances must be supported
- Keycloak is treated as a Java process for monitoring purposes
- The supported deployment shape is standalone Keycloak only
- The supported storage mode is the built-in database only
- The supported auth family is OIDC username/password flows only

## Monitoring Requirements
The monitoring system must collect time-series data at a 1 second interval.

Required benchmark-time monitoring:
- request latency
- requests per second
- Keycloak CPU utilization
- Keycloak JVM heap memory utilization
- Keycloak JVM non-heap memory utilization
- overall process memory usage

Monitoring rules:
- monitor the overall Keycloak Java process
- do not monitor individual benchmark goroutines
- do not monitor network I/O
- stop the benchmark immediately on Keycloak failure
- do not retry failed Keycloak operations

The implementation should distinguish, where practical:
- container-level resource usage
- Java process usage
- JVM heap and non-heap usage

## Results and Reporting Requirements
The system must persist benchmark results to files so operators can compare runs later.

Persistence rules:
- use file storage only
- do not implement a database for result storage
- do not implement automatic cleanup or retention management
- write machine-readable result files suitable for later comparison

Report requirements:
- CLI-only, human-digestible output
- include average latency
- include p95 latency
- include p99 latency
- include requests per second
- include CPU utilization over time summary
- include JVM heap and non-heap usage over time summary
- support comparison across multiple saved result files

## Integration Testing Requirements
The project must use Testcontainers for Go to provision Keycloak for integration tests.

Rules for the test environment:
- use the latest Keycloak image by default
- integration tests require Docker and must fail hard if Docker is unavailable
- test containers only need admin username and password configured at startup
- the benchmark system itself is responsible for creating realms and clients based on the load configuration
- integration tests must validate that the benchmark client can target Testcontainers-managed Keycloak instances

## Technical Architecture Decisions
These decisions are fixed for the initial implementation:

- **Language**: Go
- **Build and environment**: Nix Flakes
- **CLI framework**: Cobra
- **Live dashboard**: Bubble Tea
- **Config model**: central config object shared by CLI, benchmark engine, dashboard, and tests
- **Integration testing**: Testcontainers for Go
- **HTTP transport**: standard `net/http` with connection reuse and tuning for load generation
- **Monitoring**: JVM-aware Keycloak monitoring with time-series sampling every 1 second
- **Persistence**: file-based result storage
- **Comparison UI**: standard CLI output only

## Proposed Command Model
The implementation should expose a command model equivalent to:

- `keycloak-benchmark run`
- `keycloak-benchmark report`
- `keycloak-benchmark compare`
- `keycloak-benchmark version`

Expected behavior:
- `run` executes a benchmark and displays a live dashboard
- `report` prints a human-readable summary from one result file
- `compare` prints a human-readable comparison across result files
- `version` prints build information

## Quality Requirements
- The project must build through `nix build`
- The development environment must be available through `nix develop`
- The flake must expose package outputs, checks, formatter outputs, and CI-test-capable checks
- Target static Linux builds
- Target static or maximally self-contained macOS builds as far as platform constraints allow
- Integration tests must run in CI where Docker is available

## Acceptance Criteria
- The project builds with Nix and runs its checks through the flake
- The CLI can execute a benchmark against Keycloak using admin username and password
- The benchmark dashboard shows live latency, RPS, CPU, heap, and non-heap metrics
- Result files can be written and loaded later
- The CLI can compare multiple saved result files
- Integration tests can provision disposable Keycloak instances with Testcontainers
- The benchmark stops immediately on Keycloak failure without retry
- The implementation stays within the approved benchmark scope and non-goals

## Risks and Constraints
- Using the latest Keycloak image by default improves freshness but reduces reproducibility unless the default tag is overrideable in one place
- Full static linking on macOS may not always be achievable; prefer maximally self-contained Go builds when full static linking is not supported
- JVM-specific metrics may require container-aware process discovery or JVM tooling access depending on environment
