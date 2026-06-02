## Purpose

This document tracks design decisions that remain unresolved after the PRD and technical design discussions.

Resolved decisions should be moved into [technical-design.md](/home/darius/code/fact-checker/docs/technical-design.md) once agreed. This file should stay short and only contain questions that still affect implementation planning.

## Already Resolved

These were discussed and agreed already:

- one repository with two binaries: `api` and `worker`
- domain-oriented module layout rather than a pure pipeline-first layout
- practical DDD approach with explicit bounded contexts
- standard library `net/http` as the first HTTP stack
- `sqlc` over `database/sql` for SQL access
- standalone DB migrations using a tool like `goose`
- repositories returning domain-facing records and audit read models
- worker pipeline implemented as one orchestrator with explicit stage calls
- append-only stage artifacts

## Remaining Open Questions

No major unresolved questions remain from this design pass.

Two decisions are worth keeping visible because they change the implementation posture:

- end-to-end tests should use real providers rather than mocked provider adapters
- implementation may start from the current architecture docs without a separate pre-scaffolding interface/schema pass

New questions should be added here only if they materially affect module boundaries, persistence shape, or external contracts.
