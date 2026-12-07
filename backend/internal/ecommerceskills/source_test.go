package ecommerceskills

import (
	"strings"
	"testing"
)

func TestMethodDigestNormalizesWindowsLineEndings(t *testing.T) {
	lf := []byte("MIT License\n\nPermission is granted.\n")
	crlf := []byte(strings.ReplaceAll(string(lf), "\n", "\r\n"))

	if methodDigest(lf) != methodDigest(crlf) {
		t.Fatal("digest changed when LF line endings were checked out as CRLF")
	}
}
