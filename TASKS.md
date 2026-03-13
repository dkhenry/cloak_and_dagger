# Keycloak Benchmarking CLI Application - Implementation Plan

## Mission
This document is an execution playbook for another AI agent. Implement the Keycloak benchmarking application described in `PRD.md` using the decisions already resolved during planning. Do not reopen architectural decisions that are fixed here.

## How To Use This Document
- Implement phases in order.
- Do not expand scope beyond the fixed requirements in this file.
- Treat `PRD.md` as the product authority and this file as the delivery plan.
- Prefer small, testable increments inside each phase.
- Complete each task with code, tests, and any necessary documentation updates.
- If a platform constraint blocks a requirement, implement the closest viable behavior and document the exact limitation.

## Fixed Product And Architecture Decisions

### Runtime And Build
- The project is written in Go.
- The project must be built and developed with Nix Flakes.
- The flake must support `nix develop` and `nix build`.
- The flake must expose:
  - the CLI package
  - checks
  - formatter outputs
  - CI-test-capable outputs
- Target static Linux builds.
- Target static macOS builds. If full static Darwin linking is not possible, implement the most self-contained Darwin build the toolchain allows and document the limitation.

### CLI And UX
- Use Cobra for the CLI framework.
- Use Bubble Tea only as a live dashboard during benchmark execution.
- The default operator flow is non-interactive.
- Reporting and comparison remain standard Cobra commands.

### Keycloak Scope
- Support standalone Keycloak only.
- Do not support clusters.
- Assume Keycloak uses its built-in database in the supported test path.
- Support OIDC username/password flows only.
- Do not support service accounts, API keys, MFA, or custom workflows.
- Support multiple Keycloak instances.

### Benchmark Workflows
- Implement only these workflows:
  - login/logout
  - token refresh
  - user CRUD
  - client management
- Do not implement any other Keycloak benchmark workflows in the initial version.

### Load Model
- The benchmark load model must scale from a primary load parameter.
- Derived values must scale with the configured load:
  - number of concurrent users
  - target requests per second
  - benchmark duration
  - ramp-up and ramp-down behavior
  - number of realms to create
  - number of clients to create
  - number of users required by the test workflows
- The first implementation must support up to:
  - 1000 concurrent users
  - 10000 requests per second
  - 1 hour duration

### Monitoring And Failure Behavior
- Sampling interval is fixed at 1 second.
- Track the overall Keycloak Java process, not individual benchmark goroutines.
- Do not monitor network I/O.
- Monitoring must be JVM-aware and include:
  - CPU usage
  - overall process memory
  - JVM heap usage
  - JVM non-heap usage
  - metaspace when available
- On Keycloak failure, stop the benchmark immediately.
- Do not implement retry logic.

### Results And Reporting
- Use file-based result storage.
- Do not implement a database-backed history store.
- Do not implement automatic result retention or cleanup.
- Provide human-readable CLI reporting.
- Report at minimum:
  - average latency
  - p95 latency
  - p99 latency
  - requests per second
  - CPU usage over time summary
  - JVM heap and non-heap usage over time summary

### Test Infrastructure
- Use `github.com/testcontainers/testcontainers-go`.
- Use the latest Keycloak image by default.
- Integration tests must fail hard if Docker is unavailable.
- Testcontainers should configure admin username and password at startup.
- Realms, clients, and users for benchmark scenarios must be created by the benchmark system based on the load parameter.

## Target Architecture

### Core Components
```text
Cobra Commands -> Config Layer -> Benchmark Engine
       |                |             |
       |                |             v
       |                |      Monitoring Coordinator
       |                |             |
       v                v             v
Bubble Tea Dashboard  REST Client -> Keycloak
       |                              |
       v                              v
 Metrics Stream                Result Aggregation -> File Storage

Integration Tests -> Testcontainers -> Keycloak Containers
```

### Monitoring Architecture
- Use the Keycloak metrics endpoint as the primary source for JVM-aware metrics.
- Start Testcontainers-managed Keycloak with metrics and health endpoints enabled.
- Poll the metrics endpoint every 1 second during a benchmark run.
- Use Docker container metadata only for local test/bootstrap coordination, not as the sole source of JVM telemetry.
- If the target Keycloak instance does not expose the required metrics endpoint, fail fast with a clear error.

### Expected Command Model
- `keycloak-benchmark run`
- `keycloak-benchmark report`
- `keycloak-benchmark compare`
- `keycloak-benchmark version`

### Suggested Project Layout
```text
keycloak-benchmark/
├── flake.nix
├── flake.lock
├── cmd/
│   └── benchmark/
│       └── main.go
├── internal/
│   ├── app/
│   ├── benchmark/
│   ├── client/
│   ├── config/
│   ├── monitor/
│   ├── report/
│   ├── storage/
│   ├── testenv/
│   └── tui/
├── pkg/
│   └── types/
├── test/
│   └── integration/
├── PRD.md
└── TASKS.md
```

## Phase 1: Nix And Flake Foundation

### NIX-1 Create the flake foundation
- **Implement**
  - Create `flake.nix` and generate `flake.lock`.
  - Pin `nixpkgs`.
  - Define standard outputs for supported systems.
- **Include**
  - package output for the CLI
  - dev shell output
  - formatter output
  - checks output
- **Acceptance**
  - `nix flake show` exposes the expected outputs.

### NIX-2 Build the Go development shell
- **Implement**
  - Add Go toolchain and core developer tooling to the `devShell`.
  - Include formatting, linting, and test tooling used by the project.
  - Ensure the shell supports local development and CI parity.
- **Acceptance**
  - `nix develop` provides a usable shell for formatting, building, and testing.

### NIX-3 Define release-oriented package builds
- **Implement**
  - Configure Linux release builds to prefer static linking.
  - Configure macOS release builds to prefer static or maximally self-contained linking.
  - Inject build metadata for version reporting.
- **Acceptance**
  - `nix build` produces a runnable CLI artifact.
  - Build outputs are system-specific and documented.

### NIX-4 Implement flake checks and CI alignment
- **Implement**
  - Expose formatter and test checks through the flake.
  - Ensure checks can run unit and integration test entrypoints.
  - Wire the flake so CI can run the same checks locally available via Nix.
- **Acceptance**
  - Flake checks are callable and appropriate for CI use.

### NIX-5 Bootstrap the Go module and skeleton
- **Implement**
  - Create `go.mod`.
  - Create the main package entrypoint.
  - Create the internal package skeleton from the target layout.
- **Acceptance**
  - The repository builds as a minimal Go CLI under Nix.

## Phase 2: CLI And Application Foundation

### CLI-1 Implement the Cobra command tree
- **Implement**
  - Root command.
  - `run`, `report`, `compare`, and `version` subcommands.
  - Shared persistent flags for connection and execution settings.
- **Acceptance**
  - The CLI prints structured help and all required subcommands exist.

### CLI-2 Define the shared configuration model
- **Implement**
  - A central config structure shared by CLI commands, benchmark engine, dashboard, monitoring, and tests.
  - Validation rules for all required inputs.
  - Support for CLI flags and internal configuration propagation.
- **Required fields**
  - Keycloak base URL
  - admin username
  - admin password
  - load parameter
  - concurrency
  - request rate
  - duration
  - ramp-up and ramp-down
  - output file path
- **Acceptance**
  - Invalid config fails before benchmark execution begins.

### CLI-3 Implement the non-interactive run flow
- **Implement**
  - `run` command that starts from flags only.
  - Console progress output suitable for non-interactive use.
  - Hand-off into the benchmark engine and dashboard stream.
- **Acceptance**
  - A run can start without interactive prompts.

### CLI-4 Implement the Bubble Tea live dashboard
- **Implement**
  - A read-only dashboard shown during `run` execution.
  - Live panels for latency, RPS, CPU, JVM heap, and JVM non-heap metrics.
  - Run status, elapsed time, and cancellation state.
- **Do not implement**
  - interactive benchmark setup wizard
  - reporting UI inside Bubble Tea
- **Acceptance**
  - The dashboard can render live updates during a benchmark run.

### CLI-5 Implement version and build metadata reporting
- **Implement**
  - `version` command.
  - Display version, commit, build date, and target platform.
- **Acceptance**
  - Build metadata appears in the compiled binary.

## Phase 3: Keycloak Test Infrastructure

### TEST-1 Add Testcontainers support and Docker preflight
- **Implement**
  - Testcontainers integration package.
  - Docker availability preflight used by integration tests.
  - Fail-hard behavior when integration tests are invoked without Docker.
- **Acceptance**
  - Integration test startup aborts clearly when Docker is unavailable.

### TEST-2 Bootstrap Keycloak containers for tests
- **Implement**
  - Start the latest Keycloak image by default.
  - Set admin username and password at container startup.
  - Enable health and metrics endpoints on the Keycloak container.
  - Wait for a healthy, ready Keycloak instance before tests proceed.
- **Acceptance**
  - Test code can obtain base URL, admin credentials, and metrics endpoint from the test environment.

### TEST-3 Implement test environment helpers
- **Implement**
  - Shared helpers for creating one or more Keycloak instances.
  - Helper APIs that return connection info and cleanup hooks.
  - Support for multiple instances for future benchmark topologies.
- **Acceptance**
  - Integration tests can provision and clean up isolated Keycloak environments.

### TEST-4 Implement benchmark bootstrap helpers
- **Implement**
  - Code paths that create realms, clients, and users through the benchmark system rather than pre-baked imports.
  - Scaling rules that derive realm and client counts from the load parameter.
  - Reusable bootstrap helpers that integration tests can call directly.
- **Acceptance**
  - Integration tests can stand up a fresh Keycloak and populate benchmark prerequisites through application code.

### TEST-5 Create integration test suites
- **Implement**
  - Authentication smoke test.
  - Realm and client bootstrap test.
  - Workflow execution smoke tests.
  - Metrics endpoint availability test.
- **Acceptance**
  - Integration tests validate the critical path against disposable Keycloak containers.

## Phase 4: Keycloak Client And Benchmark Engine

### API-1 Implement the admin authentication client
- **Implement**
  - Admin login using username and password.
  - Access token handling.
  - Token refresh when needed during long-running benchmarks.
  - Fail-fast error propagation.
- **Acceptance**
  - The client can authenticate against standalone Keycloak.

### API-2 Implement the supported Keycloak workflows
- **Implement**
  - login/logout flow
  - token refresh flow
  - user CRUD flow
  - client management flow
- **Do not implement**
  - unsupported Keycloak operations
- **Acceptance**
  - Each approved workflow has a tested client implementation.

### API-3 Implement workload bootstrap and fixture creation
- **Implement**
  - Realm creation strategy derived from load.
  - Client creation strategy derived from load.
  - User creation strategy derived from load.
  - Cleanup behavior for temporary benchmark entities when appropriate.
- **Acceptance**
  - The benchmark engine can prepare its own workload prerequisites.

### API-4 Implement the load generation engine
- **Implement**
  - Concurrency control.
  - Request-rate control.
  - Ramp-up and ramp-down scheduling.
  - Shared HTTP transport with tuned connection reuse.
- **Acceptance**
  - The engine can run controlled workloads up to the approved maximums.

### API-5 Implement fail-fast benchmark orchestration
- **Implement**
  - Immediate benchmark cancellation on Keycloak failure.
  - No retry behavior for failed Keycloak operations.
  - Coordinated shutdown across workers, monitor, dashboard, and storage.
- **Acceptance**
  - A fatal Keycloak error terminates the run cleanly and deterministically.

## Phase 5: Monitoring And Telemetry Collection

### MON-1 Implement Keycloak monitoring target discovery
- **Implement**
  - Target metrics endpoint discovery from runtime configuration.
  - Support for one or more Keycloak instances.
  - Mapping between benchmark target and monitor target.
- **Architecture rule**
  - Use the Keycloak metrics endpoint as the authoritative source of JVM metrics because the benchmark may run on the same or a separate machine.
- **Acceptance**
  - The monitor can resolve the correct metrics endpoint for each benchmark target.

### MON-2 Implement CPU and process memory sampling
- **Implement**
  - Poll CPU-related metrics every 1 second.
  - Capture process-level memory values every 1 second.
  - Distinguish process-level values from container-level values when both are available.
- **Acceptance**
  - CPU and overall memory samples are emitted as a time series for the full run.

### MON-3 Implement JVM heap and non-heap sampling
- **Implement**
  - Parse JVM memory metrics from the Keycloak metrics endpoint.
  - Capture heap used, non-heap used, and metaspace when exposed.
  - Normalize sampled values into the internal metrics model.
- **Acceptance**
  - JVM heap and non-heap samples are available for storage and display.

### MON-4 Implement the monitoring coordinator
- **Implement**
  - A monitoring loop synchronized with benchmark lifecycle.
  - One-second sampling throughout the run.
  - Fan-out of monitoring samples to dashboard and result aggregation.
  - Fail-fast behavior when required metrics become unavailable.
- **Acceptance**
  - Monitoring starts with the benchmark and stops cleanly at benchmark end.

### MON-5 Implement dashboard metric streaming
- **Implement**
  - Non-blocking stream from monitoring and workload engine into Bubble Tea.
  - Rolling summaries suitable for terminal display.
  - Clear rendering of CPU, heap, non-heap, latency, and RPS.
- **Acceptance**
  - The dashboard stays responsive during load execution.

## Phase 6: Metrics Model And File Storage

### DATA-1 Define the internal metrics schema
- **Implement**
  - Structures for benchmark configuration metadata.
  - Structures for latency samples or distributions.
  - Structures for throughput metrics.
  - Structures for JVM-aware monitoring samples.
- **Required fields**
  - timestamps
  - benchmark identity
  - workflow name
  - concurrency
  - request rate
  - latency summary
  - CPU samples
  - process memory samples
  - heap samples
  - non-heap samples
- **Acceptance**
  - A single run can be represented in a stable Go model.

### DATA-2 Implement aggregation logic
- **Implement**
  - Aggregate latency into average, p95, and p99.
  - Aggregate throughput into run-level summaries.
  - Preserve one-second JVM and CPU time series for reporting.
- **Acceptance**
  - The aggregated result contains both summaries and raw-enough time-series data for comparison.

### DATA-3 Implement result file persistence
- **Implement**
  - JSON-based file storage for benchmark results.
  - Schema version field.
  - Metadata for build info and target Keycloak details.
- **Rules**
  - Use file storage only.
  - Do not implement a database.
  - Do not implement automatic cleanup.
- **Acceptance**
  - A benchmark run writes a loadable result file.

### DATA-4 Implement result loading and validation
- **Implement**
  - Read stored result files back into memory.
  - Validate schema version and required fields.
  - Provide clear user-facing errors for malformed or incompatible files.
- **Acceptance**
  - `report` and `compare` can load persisted benchmark files safely.

## Phase 7: Reporting And Comparison

### RPT-1 Implement single-run reporting
- **Implement**
  - Human-readable CLI summary for one result file.
  - Present average, p95, p99, RPS, CPU summary, heap summary, and non-heap summary.
  - Present benchmark configuration and target metadata.
- **Acceptance**
  - `report` produces readable output without requiring a TUI.

### RPT-2 Implement multi-run comparison
- **Implement**
  - Comparison across two or more result files.
  - Delta calculations for latency, throughput, CPU, heap, and non-heap.
  - Consistent text layout for terminal use.
- **Acceptance**
  - `compare` can show relative changes between runs.

### RPT-3 Implement command wiring for report and compare
- **Implement**
  - Cobra handlers for loading files and printing output.
  - Input validation and file existence checks.
  - Exit codes suitable for automation.
- **Acceptance**
  - Reporting commands are scriptable and human-readable.

## Phase 8: Hardening, Testing, And Delivery

### FIN-1 Implement unit test coverage for core packages
- **Implement**
  - Config validation tests.
  - Aggregation tests.
  - Report formatting tests.
  - Monitor parsing tests.
- **Acceptance**
  - Core packages have meaningful, deterministic unit coverage.

### FIN-2 Expand integration test coverage
- **Implement**
  - End-to-end benchmark smoke test against Testcontainers Keycloak.
  - Fail-fast behavior test.
  - Metrics collection validation test.
  - Result file generation and reload test.
- **Acceptance**
  - The main runtime path is validated against real Keycloak instances.

### FIN-3 Finalize documentation and operator guidance
- **Implement**
  - README instructions for `nix develop`, `nix build`, and core commands.
  - Document Docker requirement for integration tests.
  - Document required Keycloak metrics endpoint configuration for external targets.
  - Document result file usage for report and compare workflows.
- **Acceptance**
  - A new operator can build and run the tool from repository documentation.

### FIN-4 Validate release readiness
- **Implement**
  - Run flake checks.
  - Validate build outputs.
  - Validate command help and version output.
  - Validate one representative benchmark run and one comparison flow.
- **Acceptance**
  - The project is ready for handoff with reproducible build, test, and execution paths.

## Final Acceptance Checklist
- [ ] `nix develop` works.
- [ ] `nix build` works.
- [ ] Flake outputs include package, checks, and formatter.
- [ ] Cobra commands exist for `run`, `report`, `compare`, and `version`.
- [ ] Bubble Tea acts as a live run dashboard only.
- [ ] Integration tests provision Keycloak with Testcontainers and fail hard when Docker is unavailable.
- [ ] The benchmark system creates realms, clients, and users based on load.
- [ ] Only supported Keycloak workflows are implemented.
- [ ] Monitoring collects CPU, process memory, JVM heap, and JVM non-heap metrics every 1 second.
- [ ] Monitoring uses Keycloak metrics endpoints as the primary JVM telemetry source.
- [ ] Benchmarks fail fast on Keycloak failure and do not retry.
- [ ] Result files are written and can be consumed by `report` and `compare`.
- [ ] CLI output includes average, p95, p99, RPS, CPU summary, heap summary, and non-heap summary.
