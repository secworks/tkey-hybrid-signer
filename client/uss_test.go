package main

import (
	"bytes"
	"testing"
)

func TestSignerUSS(t *testing.T) {
	const prefix = "tkey-hybrid-signer:v1:mldsa87-p384\x00"

	t.Run("prefix only", func(t *testing.T) {
		if got := signerUSS(nil); string(got) != prefix {
			t.Fatalf("USS = %q, want %q", got, prefix)
		}
	})

	t.Run("append user bytes", func(t *testing.T) {
		userUSS := []byte{0x00, 0xff, 'a', '\n'}
		want := append([]byte(prefix), userUSS...)
		if got := signerUSS(userUSS); !bytes.Equal(got, want) {
			t.Fatalf("USS = %x, want %x", got, want)
		}
	})
}
