# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.3.0] - 2026-12-17

### Added

- Go package `conformance` with shared List pagination cases for Desire Store clients (HYPERFLEET-1978)

### Changed

- `DesireList.next_cursor` remains optional and declares `minLength: 1`. Clients complete the scan when the field is omitted, pass a nonempty token unchanged, and fail the scan on an explicit empty string without returning partial results. The request `cursor` schema is unchanged (HYPERFLEET-1978)

## [0.2.2] - 2026-11-17

### Changed

- `resource_id` and `target_version` on `DesireWrite` declare `minLength: 1`. The API already rejects empty values. The wire format does not change, except that the contract now declares an empty `resource_id` or `target_version` invalid. The 400 response description lists an empty `resource_id` and an empty `target_version` on a write (HYPERFLEET-1825)

## [0.2.1] - 2026-11-13

### Added

- `target_version` on `DesireReference`: List returns it on ReadDesire references, so the Applier can watch the object at that version without a Get of every ReadDesire. The field is optional, so the change is additive within v1 (HYPERFLEET-1923)

### Fixed

- The `HYPERFLEET-CNF-001` client action depends on the desire type. ReadDesire and DeleteDesire have no update, so "read, then update" applied only to ApplyDesire (HYPERFLEET-1923)
- The sweeper's owner exemption does not take effect until HYPERFLEET-1937 changes the shared store interface. Until then the sweeper gets `HYPERFLEET-CNF-004` on objects that a different caller owns (HYPERFLEET-1923)

## [0.2.0] - 2026-11-12

### Added

- The five REST v1 operations under `/partitions/{partition}/desires`: list, get, write, write status, and delete, with the status codes, the compare-and-swap rules, keyset pagination, the delete read-after-timeout rule, and the owner binding from the Desire Store detailed design (HYPERFLEET-1821)
- `DesireId` with the colon encoding, and the `Desire`, `DesireReference`, `DesireList`, `DesireWrite`, and `StatusWrite` schemas (HYPERFLEET-1821)
- RFC 9457 problem responses for 400, 401, 403, 404, 409, 422, 429, 500, 503, and a default response for unlisted statuses, with `HYPERFLEET-CNF-001` to `HYPERFLEET-CNF-004` as the four 409 codes (HYPERFLEET-1821)
- Bearer authentication scheme, and the v1 compatibility rules in the service description (HYPERFLEET-1821)
- `make check-types` and a CI step that build Go types and a client generated from the schema with `oapi-codegen` (HYPERFLEET-1821)

### Changed

- Go version of the root module from 1.25.0 to 1.26.0 (HYPERFLEET-1821)

## [0.1.0] - 2026-11-11

### Added

- Repository scaffold from `hyperfleet-api-spec-template`: TypeSpec build, Spectral lint, CI, release workflow, and pre-commit hooks
- Go module `github.com/openshift-hyperfleet/hyperfleet-desire-store-spec` with the `schemas` package that embeds the generated contract
- Service definition with the `/api/hyperfleet/desire-store/v1` route prefix and no operations yet

[Unreleased]: https://github.com/openshift-hyperfleet/hyperfleet-desire-store-spec/compare/v0.3.0...HEAD
[0.3.0]: https://github.com/openshift-hyperfleet/hyperfleet-desire-store-spec/compare/v0.2.2...v0.3.0
[0.2.2]: https://github.com/openshift-hyperfleet/hyperfleet-desire-store-spec/compare/v0.2.1...v0.2.2
[0.2.1]: https://github.com/openshift-hyperfleet/hyperfleet-desire-store-spec/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/openshift-hyperfleet/hyperfleet-desire-store-spec/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/openshift-hyperfleet/hyperfleet-desire-store-spec/releases/tag/v0.1.0
