// Package runs owns the lifecycle of a fact-check run.
//
// A run is the business record for one fact-check attempt over one submitted
// claim. It should hold domain meaning such as status, normalized claim
// metadata, final result, and audit visibility.
package runs
