package main

import (
	"bytes"
	"crypto/sha512"
	"encoding/asn1"
	"encoding/hex"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"testing"

	"github.com/cloudflare/circl/sign/mldsa/mldsa87"
)

const vectorMessage = "The quick brown fox jumps over the lazy dog."
const vectorContext = "The lethargic, colorless dog sat beneath the energetic, stationary fox."

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func vectorRepresentative(t *testing.T, input, context string) []byte {
	t.Helper()
	message, err := representative(sha512.Sum512([]byte(input)), []byte(context))
	if err != nil {
		t.Fatal(err)
	}
	return message
}

func TestRFC10073Vectors(t *testing.T) {
	key, err := parsePublicKey(fixture(t, "rfc10073-p384.pub"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ file, context string }{
		{"rfc10073-p384.sig", ""},
		{"rfc10073-p384-context.sig", vectorContext},
	} {
		t.Run(tc.file, func(t *testing.T) {
			signature := fixture(t, tc.file)
			rep := vectorRepresentative(t, vectorMessage, tc.context)
			if err := key.verify(rep, signature); err != nil {
				t.Fatal(err)
			}
			der := signature[mldsa87.SignatureSize:]
			var pair struct{ R, S *big.Int }
			rest, err := asn1.Unmarshal(der, &pair)
			if err != nil || len(rest) != 0 {
				t.Fatalf("parse RFC vector DER: %v, %d trailing bytes", err, len(rest))
			}
			raw := make([]byte, rawSignatureSize)
			copy(raw, signature[:mldsa87.SignatureSize])
			pair.R.FillBytes(raw[mldsa87.SignatureSize : mldsa87.SignatureSize+p384ScalarSize])
			pair.S.FillBytes(raw[mldsa87.SignatureSize+p384ScalarSize:])
			encoded, err := encodeSignature(raw)
			if err != nil || !bytes.Equal(encoded, signature) {
				t.Fatalf("device encoding differs from RFC vector: %v", err)
			}
		})
	}
}

func TestRejectInvalidCompositeSignatures(t *testing.T) {
	key, err := parsePublicKey(fixture(t, "rfc10073-p384.pub"))
	if err != nil {
		t.Fatal(err)
	}
	message := vectorRepresentative(t, vectorMessage, "")
	signature := fixture(t, "rfc10073-p384.sig")
	badMLDSA := bytes.Clone(signature)
	badMLDSA[0] ^= 1
	badECDSA := bytes.Clone(signature)
	badECDSA[len(badECDSA)-1] ^= 1
	for _, tc := range []struct {
		name     string
		msg, sig []byte
	}{
		{"changed message", vectorRepresentative(t, vectorMessage+"!", ""), signature},
		{"wrong context", vectorRepresentative(t, vectorMessage, vectorContext), signature},
		{"changed ML-DSA", message, badMLDSA},
		{"changed ECDSA", message, badECDSA},
		{"missing ECDSA", message, signature[:mldsa87.SignatureSize]},
		{"trailing data", message, append(bytes.Clone(signature), 0)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := key.verify(tc.msg, tc.sig); err == nil {
				t.Fatal("invalid signature accepted")
			}
		})
	}
}

func TestDeviceSigningInput(t *testing.T) {
	key := fixture(t, "rfc10073-p384.pub")
	message := vectorRepresentative(t, vectorMessage, "")
	// Independently calculated from RFC 10073 and FIPS 204 using Python hashlib.
	const expected = "7cafdecad001c57c4c24c178de024a395e1670d6e6183ac34449e9c85bb5a692b731cba5ce0ebecd9faf31c8a56552e40149b859eb9c60a53e348b4cb2dcf3e417aba98a3d2570a3da9c18640b3ab9b23a607ec19d276a3cc47ca5949b207eb52d86ee766267659254602c842e9fe22c"
	if got := hex.EncodeToString(signingInput(key, message)); got != expected {
		t.Fatalf("incorrect device signing input: %s", got)
	}
}

func TestVerifyCommand(t *testing.T) {
	input := filepath.Join(t.TempDir(), "message")
	if err := os.WriteFile(input, []byte(vectorMessage), 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"verify", "-pubkey", "testdata/rfc10073-p384.pub",
		"-sig", "testdata/rfc10073-p384-context.sig"}
	withContext := append(append([]string(nil), args...), "-context", vectorContext, input)
	if err := run(withContext, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := run(append(args, input), io.Discard); err == nil {
		t.Fatal("verify accepted a signature with the wrong context")
	}
}
