// Package intake owns external entrypoints into the system.
//
// Intent:
//   - HTTP request and response contracts
//   - handler-level validation
//   - auth and rate-limit integration points
//   - invoking the application workflow that creates a run and enqueues a job
//
// It should not own fact-check verdict logic or provider-specific concerns.
package intake
