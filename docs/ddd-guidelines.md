## Purpose

This project follows a practical domain-driven design approach. The goal is not to mimic textbook DDD mechanically. The goal is to keep business language, business rules, and system boundaries explicit so the code stays understandable as the fact-checking workflow grows.

Use this document during planning, implementation, refactoring, and reviews.

## What DDD Means Here

For this project, DDD means:

- the code should reflect the problem domain, not just infrastructure choices
- core business concepts should have explicit names and ownership
- rules about fact-checking should live in domain and policy modules, not in controllers or provider adapters
- workflows should orchestrate domain behavior instead of containing every rule inline
- infrastructure should be replaceable without rewriting the meaning of the system

This does not mean:

- every package needs heavy abstraction
- every value needs a class-like wrapper
- every module needs to be generic
- every boundary must become a microservice

## Ubiquitous Language

Prefer these terms consistently in code, docs, tests, and conversations:

- `claim`
- `atomic claim`
- `fact check run`
- `job`
- `validation`
- `claim analysis`
- `retrieval strategy`
- `source cluster`
- `provenance collapse`
- `per-source analysis`
- `deterministic gate`
- `final result`
- `verdict`
- `confidence`
- `primary source`
- `trusted source registry`
- `domain category`
- `metric policy`

If a new concept matters enough to shape logic or data, name it explicitly and add it here.

## Bounded Context Discipline

Do not let one module absorb all logic because it feels faster in the moment.

Use these working boundaries:

- `intake`: HTTP-facing request handling and auth concerns
- `runs`: lifecycle of a fact-check run
- `jobs`: async execution concerns
- `evaluation`: fact-check workflow orchestration
- `sources`: source discovery, fetching, dedup, provenance
- `policy`: business rules and scoring rules
- `providers`: concrete integrations

When adding code, ask:
- does this logic describe the business, the workflow, or the infrastructure?
- which module owns the language for this concept?
- if I swap provider or framework, does this code still belong here?

## Separation of Responsibilities

### Domain and Policy

Should contain:
- domain types
- invariants
- policy decisions
- business comparisons
- verdict and confidence rules

Should not contain:
- HTTP request parsing
- raw SQL queries
- provider SDK calls

### Application Workflows

Should contain:
- stage orchestration
- transaction boundaries where needed
- calls between domain-owned interfaces
- retry coordination at use-case level

Should not contain:
- hardcoded provider SDK logic
- controller-specific response formatting
- scattered business rules that belong in policy

### Infrastructure

Should contain:
- database repositories
- provider adapters
- HTTP server setup
- configuration loading
- metrics and logging wiring

Should not contain:
- the meaning of verdicts
- the evidence floor rules
- primary-source sufficiency rules

## Aggregates and Entities

Use aggregates only where transactional consistency and lifecycle ownership matter.

For this project:
- `FactCheckRun` is an aggregate root
- `Job` is a separate execution entity
- stage artifacts are associated records, not things the run aggregate must fully load and own in memory

This matters because not every related table should become part of one giant in-memory object graph.

## Value Objects

Use value objects where they clarify meaning or prevent illegal states.

Good candidates:
- verdict
- confidence band
- domain category
- metric key
- source tier
- normalized claim fields

Do not wrap primitives just for style. Introduce typed values when they reduce ambiguity.

## Repositories

Repositories should expose business-relevant persistence operations, not generic database access everywhere.

Prefer methods like:
- `CreateRun`
- `FindRunByID`
- `AppendStageArtifact`
- `FinalizeRun`
- `ClaimNextJob`

Avoid leaking SQL-shaped behavior into every caller.

## Policies Over Condition Sprawl

When you see growing `if` trees based on category, source type, or metric, move that logic into typed policies.

Example smell:
- controllers, worker stages, and provider adapters each checking whether a claim is `official_stats`

Preferred approach:
- one policy lookup
- shared policy object
- explicit methods or fields that drive behavior

## Domain Events

Do not overengineer events in v1, but think in terms of meaningful transitions:
- run created
- job claimed
- validation failed
- evidence floor failed
- run completed

Even if these stay as method calls and logs initially, naming transitions clearly will help later if eventing becomes useful.

## Testing Guidance

Test from the highest seam that verifies behavior cleanly.

Prefer:
- API contract tests
- workflow tests for the run pipeline
- policy tests for verdict and confidence rules
- repository tests for persistence behavior

Avoid:
- testing private helper structure
- snapshotting prompts as the main assertion
- tests that lock implementation details more than behavior

## Code Review Heuristics

When reviewing code, ask:

- Is the module owning logic that belongs to another boundary?
- Is business language clear, or did generic names creep in?
- Are provider details leaking into domain logic?
- Is orchestration mixed with policy?
- Is data modeled around the domain, or around transient SDK responses?
- Will this addition make future categories harder to add cleanly?

## Refactoring Signals

Refactor when you notice:

- one package importing too many unrelated concerns
- duplicate verdict logic in multiple stages
- controllers deciding business meaning
- repositories returning blobs that every caller has to reinterpret
- provider response shapes leaking through public interfaces
- module names like `utils`, `helpers`, or `common` becoming catch-alls

## Decision Rule

When unsure between a quick implementation and a cleaner boundary, prefer the cleaner boundary if:

- the concept is central to fact-checking correctness
- the rule will likely be reused
- the choice affects multiple claim categories
- the logic needs independent testing

Prefer the simpler implementation if:

- the code is clearly infrastructure-only
- the behavior is unlikely to vary
- introducing a new abstraction would not clarify ownership

## Working Rule For Future Sessions

Before adding a new module or abstraction, state:

1. which bounded context owns this
2. whether it is domain, application, or infrastructure code
3. what invariant or workflow it protects

That short check is enough to keep the codebase aligned without turning every change into a ceremony.
