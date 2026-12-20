// Package fuzzselftest is the planted-crasher self-test target of the M0 fuzz
// infrastructure (TASK-0005). It is test-only and deliberately boring: no
// input fails unless ASP_FUZZ_SELFTEST names a planted failure mode, so
// ordinary `go test` stays green while the budget-run eval proves that a
// panic, a limit escape and a non-contract error are detected and reported.
package fuzzselftest
