//go:build !windows

package main

// the file itself is only readable for this user
func protect(b []byte) ([]byte, error)   { return b, nil }
func unprotect(b []byte) ([]byte, error) { return b, nil }
