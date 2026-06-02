// Package jobs owns asynchronous execution mechanics.
//
// A job exists so workers can process a fact-check run safely and durably with
// retries, backoff, and queue claiming. Jobs are operational machinery, not
// the business meaning of a fact check.
package jobs
