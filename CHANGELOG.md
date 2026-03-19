# Changelog

Gommander api testing 

## [0.1.0] - 2019-10-14
- Initial Commit

## [0.3.0] - 2026-03-19

### Added
- **Typed Exit Codes**: 
  - `0`: Success
  - `1`: User/Configuration Validation Error
  - `2`: Test/Assertion Failure
- **Validation**: Fail-fast validation across Plan, Step, Task, and Request during loading.
- **Reporting Interface**: Unified reporting layer with `TableReporter` (default) and `JSONReporter` (`--format json`).
- **CLI Flags**: Added `--dry-run`, `--format`, `--verbose`, `--quiet`, and `--timeout` for more control over execution and output.
- **Documentation**: Completely overhauled `README.md` with installation, CLI usage, exit codes, and JSON format reference.

### Changed
- Refactored `Execute` methods to return structured `Result` types instead of printing directly to stdout.

## [0.2.0] - 2026-03-19

### Changed
- Upgraded project toolchain to Go 1.26 and Cobra 1.10.x with refreshed module/vendor metadata.
- CLI entrypoint now uses Cobra execution flow with non-zero exit on command/config errors.
- Replaced deprecated `ioutil` usage with supported `os`/`io` APIs.

### Breaking
- Enforced canonical JSON contract names: `previousData` and `paramsBody`.
- Legacy fields `previusData` and `ParamsBody` are now rejected with migration guidance.

### Fixed
- Reader functions now propagate read/parse/link errors instead of terminating via `log.Fatal`.
- Concurrent step execution now rejects `concurrentUsers <= 0` and avoids unsafe scheduling/division behavior.
- Request execution now deep-copies body payload per call to prevent shared-state mutation across concurrent execution.

### Added
- Added quality tooling (`.golangci.yml`, `Makefile` targets: `build`, `test`, `lint`, `vet`).
- Added fixtures under `testdata/` for valid, malformed, and legacy-contract scenarios.
- Added unit/integration tests covering command, plan, request, step, and task behavior.
