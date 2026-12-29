//go:build !linux || android

package main

func loadLinuxPreviewFont() error    { return nil }
func linuxPreviewFontFamily() string { return "" }
