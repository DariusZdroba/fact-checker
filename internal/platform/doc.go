// Package platform owns infrastructure bootstrap and shared process wiring.
//
// It should contain concerns such as configuration, logging, database setup,
// metrics setup, and process initialization. It should not own HTTP handlers or
// fact-check domain rules.
package platform
