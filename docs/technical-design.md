ready-for-agent

## Purpose

This document turns the PRD into a concrete technical design for the first backend implementation. It is intentionally narrow: one Go repository, one API binary, one worker binary, one PostgreSQL database, one initial claim category, and explicit seams for later extension.

This design follows domain-driven principles at a practical level rather than trying to implement full tactical DDD everywhere on day one. The main goal is to keep business rules, workflow orchestration, and infrastructure concerns separated so the system can grow without turning into one large service layer.

## Architecture Summary

The system will be a single repository with two binaries:

- `api`
- `worker`

Both binaries share internal packages for domain logic, application workflows, persistence, policy, and provider adapters.

High-level runtime flow:

1. Client sends `POST /claims/check`.
2. API authenticates the caller, enforces rate limits, validates request shape, creates a run, enqueues a job, and returns `job_id`.
3. Worker polls PostgreSQL for queued jobs and claims one atomically.
4. Worker executes the fact-check pipeline stage by stage.
5. Worker persists stage artifacts and updates run status throughout execution.
6. Client polls `GET /claims/check/{job_id}` for status and final result.
7. Client calls `GET /claims/check/{job_id}/audit` for the full structured audit trail.

## Bounded Contexts

The first implementation should separate the system into these bounded contexts:

### Claim Intake

Responsibility:
- external request contract
- request-shape validation
- API authentication context
- API-level rate limiting

Core concepts:
- claim check request
- client request ID
- caller identity

### Fact Check Run

Responsibility:
- lifecycle of one fact-check run
- run status transitions
- immutable final result
- audit visibility

Core concepts:
- run
- run status
- stage artifact
- final result

### Job Processing

Responsibility:
- async execution
- queue claiming
- retries
- failure classification
- worker concurrency

Core concepts:
- job
- job attempt
- retryability

### Claim Evaluation

Responsibility:
- atomicity validation
- scope validation
- claim analysis
- retrieval planning
- evidence evaluation
- verdict and confidence computation

Core concepts:
- normalized claim
- claim type
- domain category
- metric category
- evidence floor
- verdict
- confidence

### Source Intelligence

Responsibility:
- trusted-source registry
- search abstraction
- fetch abstraction
- duplicate clustering
- provenance collapse
- source-tier classification

Core concepts:
- search result
- fetched page
- source cluster
- evidence family
- source tier

### Policy

Responsibility:
- category policies
- metric policies
- tolerance rules
- primary-source requirements
- verdict constraints
- confidence weighting

Core concepts:
- category policy
- metric policy
- freshness window
- primary-source sufficiency

These contexts do not need to become separate services. They should become separate modules with explicit interfaces and ownership boundaries.

## Module Layout

Recommended repository layout:

```text
cmd/
  api/
  worker/
internal/
  intake/
  runs/
  jobs/
  evaluation/
  sources/
  policy/
  providers/
  platform/
```

Recommended module responsibilities:

### `intake`

Owns:
- HTTP request and response DTOs
- auth middleware integration points
- rate-limit checks
- controller-level request-shape validation

Must not own:
- business verdict logic
- job processing logic
- SQL details beyond calling application services

### `runs`

Owns:
- run aggregate
- run status transitions
- final result model
- audit read models

Exposes:
- create run
- mark stage status
- finalize run
- load run summary
- load run audit

### `jobs`

Owns:
- job queue model
- job claiming
- retry scheduling
- worker loop contracts

Exposes:
- enqueue
- claim next job
- mark attempt started
- mark retry
- mark failed
- mark completed

### `evaluation`

Owns:
- orchestration of the fact-check pipeline
- claim validation contracts
- claim analysis contracts
- per-source analysis contracts
- aggregation contracts
- deterministic gating and finalization

This is the main application layer for the core use case.

### `sources`

Owns:
- trusted-source registry
- retrieval planning inputs and outputs
- fetch result normalization
- duplicate clustering
- provenance collapse
- source-tier classification

### `policy`

Owns:
- typed enums and policy structs
- lookup of category and metric policy
- evidence-floor rules
- confidence scoring factors and weights
- tolerance comparison rules

This module should contain the business rules that make the system a fact checker rather than a generic search wrapper.

### `providers`

Owns:
- model provider adapters
- search provider adapters
- page fetcher adapters if externalized

Adapters here must conform to interfaces defined by the domain-oriented modules, not define the business workflow themselves.

### `platform`

Owns:
- config loading
- logging
- metrics
- database setup
- HTTP server wiring
- background worker wiring

## Layering Rules

The code should respect this dependency direction:

1. Domain and policy types
2. Application workflows
3. Infrastructure adapters
4. Delivery layer

In practice:
- `policy` and core domain types should not import HTTP, SQL, or provider SDK packages.
- `evaluation` may depend on domain interfaces, policies, and provider interfaces, but not concrete SDKs.
- `providers` and persistence adapters may depend on SDKs and database libraries.
- `cmd/api` and `cmd/worker` should mostly wire dependencies together.

## Aggregate and Entity Model

### Run Aggregate

The main aggregate root is `FactCheckRun`.

Suggested responsibilities:
- hold stable run identity
- track lifecycle status
- reference normalized claim metadata
- reference final result when completed
- guard valid status transitions

Suggested normalized fields:
- `job_id`
- `claim_text`
- `normalized_claim_hash`
- `status`
- `claim_type`
- `domain_category`
- `metric_key`
- `primary_source_applicable`
- `created_at`
- `completed_at`

### Child Artifacts

Stage outputs should not be forced into the run aggregate as large in-memory substructures. They should be persisted as child artifacts linked to the run.

Suggested artifact types:
- `validation_result`
- `claim_analysis_result`
- `retrieval_attempt`
- `fetched_page`
- `source_cluster`
- `per_source_analysis`
- `aggregate_analysis`
- `final_result`
- `raw_model_output`

This keeps the aggregate small while preserving a full audit history.

### Job Entity

The async job should be its own entity, not folded into the run aggregate.

Suggested fields:
- `id`
- `run_id`
- `status`
- `attempt_count`
- `available_at`
- `claimed_at`
- `worker_id`
- `last_error`
- `payload`

This separation matters because a run is a domain concept while a job is an execution concern.

## Database Design

PostgreSQL is the system of record.

Suggested table set:

- `fact_check_runs`
- `run_stage_artifacts`
- `jobs`
- `api_keys`
- `rate_limit_events` or an equivalent fixed-window counter table

Suggested strategy:
- keep queryable fields normalized in `fact_check_runs`
- store stage payloads as `jsonb` in `run_stage_artifacts`
- keep raw model outputs in a separate artifact type or separate table to simplify retention policies

### `fact_check_runs`

Purpose:
- authoritative run metadata
- run status summary
- final outcome summary

### `run_stage_artifacts`

Purpose:
- append-like storage for stage results
- structured JSON payloads
- audit reconstruction

Suggested fields:
- `id`
- `run_id`
- `stage_name`
- `artifact_kind`
- `sequence_no`
- `payload`
- `created_at`

### `jobs`

Purpose:
- durable queue
- retry scheduling
- worker coordination

Claiming rule:
- workers use `SELECT ... FOR UPDATE SKIP LOCKED`

## API Design

The first API will be versioned from day one under `/v1`.

### `POST /v1/claims/check`

Request:

```json
{
  "claim_text": "Romania's inflation rate was 4.9% in May 2026",
  "client_request_id": "optional-client-id",
  "debug": false
}
```

Response:

```json
{
  "job_id": "uuid",
  "status": "queued",
  "created_at": "timestamp",
  "claim_text": "Romania's inflation rate was 4.9% in May 2026",
  "status_path": "/claims/check/uuid",
  "audit_path": "/claims/check/uuid/audit"
}
```

### `GET /v1/claims/check/{job_id}`

Response shape should be compact but may include a high-level stage-progress summary while the run is active.

While in progress:
- `job_id`
- `status`
- `created_at`
- optional high-level progress metadata

When complete:
- above fields
- `result`

`result` should include:
- `claim`
- `verdict`
- `confidence_score`
- `confidence_band`
- `confidence_meaning`
- `summary`
- `sources`
- `explanation_factors`
- `limitations`

### `GET /v1/claims/check/{job_id}/audit`

Response should expose the staged structured artifacts, not raw model transcripts.
The audit endpoint is semi-stable and debug-oriented: top-level sections should remain stable, while inner artifact detail may evolve faster than the status endpoint contract.

Suggested sections:
- `run`
- `validation`
- `claim_analysis`
- `retrieval`
- `fetch`
- `source_clusters`
- `per_source_analysis`
- `aggregate_analysis`
- `finalization`

## Worker Design

The worker should be a process that loops continuously:

1. claim next available job
2. load run
3. execute pipeline
4. persist stage outputs
5. finalize run and job state

The worker should not be a generic step engine yet. A single explicit orchestrator is sufficient for v1 if the stage boundaries remain explicit.
At worker entry, the run must be checked for terminal state so duplicate or stale jobs cannot reprocess a finalized run.

Suggested orchestration entrypoint:

```text
ProcessRun(runID) -> RunCompletion
```

Inside that orchestration, each stage should have its own contract and input/output types.

## Pipeline Design

### Stage 1: Validation

Input:
- raw `claim_text`

Output:
- atomicity result
- validation errors
- deterministic signals

Responsibilities:
- catch obvious non-atomic shapes
- catch malformed empty claims
- pass structured signals into claim analysis

### Stage 2: Claim Analysis

Input:
- raw claim
- deterministic validation signals

Output:
- `in_scope`
- `claim_type`
- `domain_category`
- `metric_key`
- `time_sensitivity`
- `primary_source_applicable`
- normalized fields:
  - metric
  - value
  - unit
  - time reference
  - geography

This is the first stage where an LLM classifier is expected to contribute.

### Stage 3: Retrieval Strategy Selection

Input:
- claim analysis
- policy lookup

Output:
- trusted-source-first or fallback plan
- freshness window
- search query plan

### Stage 4: Retrieval

Input:
- retrieval plan

Output:
- candidate search hits

The first provider may combine a web search-capable LLM tool with explicit search query construction, but the retrieval module should expose search results in a provider-agnostic shape.

### Stage 5: Fetch

Input:
- top ranked candidate hits

Output:
- normalized page documents

Rules:
- fetch only top few results
- allow bounded concurrency
- skip clearly low-value pages early

### Stage 6: Dedup and Provenance Collapse

Input:
- fetched pages

Output:
- independent source clusters
- duplicate URLs per cluster
- provenance annotations

This stage must separate raw page count from independent evidence count.

### Stage 7: Per-Source Analysis

Input:
- one representative document per source cluster
- normalized claim

Output per cluster:
- support stance
- contradiction stance
- relevance
- evidence strength
- date relevance
- source tier
- cited snippets
- notes

This stage may be parallelized with bounded concurrency.

### Stage 8: Deterministic Gate

Input:
- source cluster analyses
- category policy
- metric policy

Output:
- continue
- or short-circuit result such as `insufficient_evidence`

This stage owns:
- evidence-floor enforcement
- stale-evidence checks
- primary-source requirements
- contradiction between weak evidence and overly strong model claims

### Stage 9: Aggregate Analysis

Input:
- structured per-source analyses

Output:
- proposed aggregate interpretation
- candidate verdict summary

This LLM step is optional and skipped when deterministic gating already settles the run.

### Stage 10: Finalization

Input:
- aggregate interpretation if present
- deterministic constraints
- confidence policy

Output:
- final verdict
- confidence score
- confidence band
- explanation factors
- limitations

## Policy Design

The policy layer should use typed keys and explicit structs.

Suggested core policy types:

```text
DomainCategory
MetricKey
ClaimType
SourceTier
Verdict
ConfidenceMeaning
```

Suggested policy objects:
- `CategoryPolicy`
- `MetricPolicy`
- `ConfidencePolicy`

### Category Policy Responsibilities

- whether primary source is required
- whether primary source alone can be sufficient
- default freshness window
- whether open-web fallback is allowed
- default evidence floor

### Metric Policy Responsibilities

- expected units
- value comparison logic
- rounding tolerance
- acceptable time-granularity matching

The first metric policy should be `inflation`.

## Provider Interfaces

These should be small and business-oriented.

Suggested interfaces:

- `SearchProvider`
- `PageFetcher`
- `ClaimAnalyzer`
- `SourceAnalyzer`
- `AggregateAnalyzer`

Important rule:
- the interfaces should live near the domain or application modules that consume them, not inside the adapter packages

That keeps the system dependency direction correct.

## Authentication and Rate Limiting

The API should require an operator-issued service API key.

Suggested flow:

1. read bearer token
2. hash token using the same canonical method used at creation time
3. look up active API key record
4. attach caller identity to request context

Rate limiting should happen before run creation:
- per-key limit
- global active or queued job cap

The first implementation can use a simple Postgres-backed fixed-window limiter. Precision is less important than clear behavior and operational simplicity.

Run creation and job enqueueing must happen in one database transaction so the system cannot create orphaned runs.

## Error Model

The API should use structured error responses.

Suggested stable error codes:
- `unauthorized`
- `invalid_request`
- `rate_limited`
- `queue_full`
- `not_found`
- `run_failed`

All non-2xx responses should use one shared error envelope with fields such as:
- `error_code`
- `message`
- `retryable`
- optional `retry_after_seconds`

Worker-side failures should be classified separately from API errors.

Suggested worker failure dimensions:
- `failure_stage`
- `failure_type`
- `retryable`

## Observability

Required from day one:
- structured logs
- counters
- stage-duration metrics
- queue-depth metrics
- retry metrics
- provider failure metrics

Suggested logging rule:
- one structured log event per stage transition
- include `job_id`, `run_id`, `stage`, `attempt`, and `status`

## Persistence Details

- `fact_check_runs` remains the normalized summary table for run state and final outcome.
- `run_stage_artifacts` remains append-only with `stage_name`, `artifact_kind`, and `sequence_no`.
- Raw model outputs should be stored separately from regular stage artifacts from the beginning so retention and access policies stay isolated.
- `normalized_claim_hash` should be generated from structured normalized claim fields when available, with fallback to raw text normalization earlier in the lifecycle.

## Provider and Source Decisions

- The first retrieval adapter will be an OpenAI-backed retrieval flow behind the provider interface.
- The first model adapter will cover claim analysis, per-source analysis, and aggregate analysis from day one.
- Fetched pages should go through a readability-style main-content extraction pass before deduplication and per-source analysis.
- Source tier should be stored explicitly on each source cluster as domain data.
- Trusted source registry entries may be loaded from configuration files, while policy semantics remain hardcoded in typed Go policy definitions.

## Retry and Polling Decisions

- Workers should use simple periodic polling only in the first implementation.
- Whole-job retries should use exponential backoff with jitter.
- Global system protection should cap `queued + processing` jobs rather than only active processing slots.

## Testing Strategy

- The first end-to-end tests will use real infrastructure and real providers rather than mocked provider adapters.
- Persistence should still be exercised against real PostgreSQL in those tests.
- This choice improves realism but increases cost, nondeterminism, and test brittleness; keep a smaller fast suite around policy and repository seams so iteration does not depend entirely on live providers.

## Initial Delivery Plan

Recommended implementation order:

1. project skeleton with `api` and `worker`
2. config, logging, and database wiring
3. run and job persistence
4. API key auth and request-time rate limiting
5. `POST /claims/check` and `GET /claims/check/{job_id}`
6. worker claim loop
7. validation and claim analysis contracts
8. policy layer for official statistics and inflation
9. retrieval and fetch abstractions
10. dedup and provenance collapse
11. per-source analysis
12. deterministic gate and finalization
13. audit endpoint
14. metrics and retry hardening

## Design Posture

The architecture is concrete enough to begin implementation. Remaining questions can be resolved incrementally while building, as long as new decisions continue to respect the bounded contexts, layering rules, and policy ownership defined here.
