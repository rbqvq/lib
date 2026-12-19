// Package testing provides test helpers and copies of the standard library's
// internal packages.
//
// The standard library's internal packages cannot be imported directly outside
// the standard library, so these copies exist for forks of the standard library
// to test against. Because they are only used in *_test.go files, changes to
// this package cannot break any API/ABI. It is unstable: the upstream
// internal packages are not covered by the Go compatibility promise.
package testing
