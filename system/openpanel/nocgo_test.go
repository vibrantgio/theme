//go:build !cgo

package openpanel

// The panel is presented through cgo, so a build with cgo is the other half of
// what Available must answer, beside the platform itself.
const builtWithCgo = false
