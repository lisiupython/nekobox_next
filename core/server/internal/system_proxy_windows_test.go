//go:build windows

package internal

import (
	"testing"
	"unsafe"
)

func TestInternetPerConnOptionMatchesWindowsLayout(t *testing.T) {
	valueOffset := unsafe.Offsetof(internetPerConnOption{}.Value)
	wantValueOffset := unsafe.Alignof(uintptr(0))
	if valueOffset != wantValueOffset {
		t.Fatalf("INTERNET_PER_CONN_OPTION value offset = %d, want %d", valueOffset, wantValueOffset)
	}

	wantSize := wantValueOffset + unsafe.Sizeof(uintptr(0))
	if size := unsafe.Sizeof(internetPerConnOption{}); size != wantSize {
		t.Fatalf("INTERNET_PER_CONN_OPTION size = %d, want %d", size, wantSize)
	}
}
