//go:build (!linux && !darwin && !windows) || ios

package boardhealth

func ResidentBytes() uint64 { return 0 }
