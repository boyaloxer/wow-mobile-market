// Copyright (C) 2026 boyaloxer
// SPDX-License-Identifier: GPL-2.0-only

package main

// The key is kept as Windows keeps its own passwords (DPAPI): only this Windows user can read it.

import (
	"errors"
	"syscall"
	"unsafe"
)

type blob struct {
	n uint32
	p *byte
}

var crypt, kernel = syscall.NewLazyDLL("crypt32.dll"), syscall.NewLazyDLL("kernel32.dll")

func dpapi(name string, in []byte) ([]byte, error) {
	if len(in) == 0 {
		return nil, errors.New("empty")
	}
	from, to := blob{uint32(len(in)), &in[0]}, blob{}
	ok, _, err := crypt.NewProc(name).Call(uintptr(unsafe.Pointer(&from)), 0, 0, 0, 0, 1, uintptr(unsafe.Pointer(&to)))
	if ok == 0 {
		return nil, err
	}
	out := append([]byte{}, unsafe.Slice(to.p, to.n)...)
	kernel.NewProc("LocalFree").Call(uintptr(unsafe.Pointer(to.p)))
	return out, nil
}
func protect(b []byte) ([]byte, error)   { return dpapi("CryptProtectData", b) }
func unprotect(b []byte) ([]byte, error) { return dpapi("CryptUnprotectData", b) }
