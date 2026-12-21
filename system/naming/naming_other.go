//go:build !darwin || !cgo

package naming

func platformCompare(a, b string) int { return compareGo(a, b) }
