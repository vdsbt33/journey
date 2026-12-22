//go:build !linux

package platform

// ConfigureInputMethod is a no-op outside Linux.
func ConfigureInputMethod() {}
