// Package testjunit exports finished Axiom case attempts as JUnit XML.
// Each attempt appears once. Late changes to its status or duration update
// the same testcase after cleanup.
// WithOutputFile publishes incremental XML snapshots without TestMain.
// WithReporter retains access to explicit Write and WriteFile exports.
package testjunit
