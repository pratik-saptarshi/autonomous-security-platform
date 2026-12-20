// Package fuzztargets holds the native Go fuzz targets of the M0 fuzz
// infrastructure (TASK-0005). They are test-only: no non-test code, no
// platform path. Under Amendment A5-R1 these are not live decoder targets;
// each decoder's fuzz target moves with that decoder (SUB-0005.1).
package fuzztargets
