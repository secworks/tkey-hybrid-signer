package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha3"
	"crypto/sha512"
	"encoding/asn1"
	"errors"
	"fmt"
	"math/big"

	"github.com/cloudflare/circl/sign/mldsa/mldsa87"
)

const (
	compositePrefix         = "CompositeAlgorithmSignatures2025"
	compositeLabel          = "COMPSIG-MLDSA87-ECDSA-P384-SHA512"
	p384ScalarSize          = 48
	p384PublicSize          = 1 + 2*p384ScalarSize
	p384RawSignatureSize    = 2 * p384ScalarSize
	p384MaxDERSignatureSize = 104
	publicKeySize           = mldsa87.PublicKeySize + p384PublicSize
	rawSignatureSize        = mldsa87.SignatureSize + p384RawSignatureSize
	maxSignatureSize        = mldsa87.SignatureSize + p384MaxDERSignatureSize
	muSize                  = 64
)

type compositePublicKey struct {
	mldsa mldsa87.PublicKey
	ecdsa ecdsa.PublicKey
}

func parsePublicKey(raw []byte) (*compositePublicKey, error) {
	if len(raw) != publicKeySize {
		return nil, fmt.Errorf("composite public key must be %d bytes", publicKeySize)
	}
	var key compositePublicKey
	if err := key.mldsa.UnmarshalBinary(raw[:mldsa87.PublicKeySize]); err != nil {
		return nil, fmt.Errorf("decode ML-DSA-87 public key: %w", err)
	}
	curve := elliptic.P384()
	x, y := elliptic.Unmarshal(curve, raw[mldsa87.PublicKeySize:])
	if x == nil {
		return nil, errors.New("invalid uncompressed P-384 public key")
	}
	key.ecdsa = ecdsa.PublicKey{Curve: curve, X: x, Y: y}
	return &key, nil
}

// representative constructs M' from a SHA-512 prehash and application context.
func representative(prehash [sha512.Size]byte, context []byte) ([]byte, error) {
	if len(context) > 255 {
		return nil, errors.New("application context must not exceed 255 bytes")
	}
	message := append([]byte(compositePrefix), compositeLabel...)
	message = append(message, byte(len(context)))
	message = append(message, context...)
	return append(message, prehash[:]...), nil
}

// signingInput computes external mu for pure ML-DSA with the RFC label as
// its FIPS 204 context, followed by the P-384 SHA-384 digest.
func signingInput(publicKey, message []byte) []byte {
	tr := sha3.SumSHAKE256(publicKey[:mldsa87.PublicKeySize], muSize)
	h := sha3.NewSHAKE256()
	h.Write(tr)
	h.Write([]byte{0, byte(len(compositeLabel))})
	h.Write([]byte(compositeLabel))
	h.Write(message)
	input := make([]byte, muSize, muSize+sha512.Size384)
	h.Read(input)
	digest := sha512.Sum384(message)
	return append(input, digest[:]...)
}

// encodeSignature replaces the device's fixed-width ECDSA pair with DER.
func encodeSignature(raw []byte) ([]byte, error) {
	if len(raw) != rawSignatureSize {
		return nil, fmt.Errorf("device signature must be %d bytes", rawSignatureSize)
	}
	pair := raw[mldsa87.SignatureSize:]
	r := new(big.Int).SetBytes(pair[:p384ScalarSize])
	s := new(big.Int).SetBytes(pair[p384ScalarSize:])
	order := elliptic.P384().Params().N
	if r.Sign() <= 0 || s.Sign() <= 0 || r.Cmp(order) >= 0 || s.Cmp(order) >= 0 {
		return nil, errors.New("device returned invalid P-384 signature scalars")
	}
	der, err := asn1.Marshal(struct{ R, S *big.Int }{r, s})
	if err != nil {
		return nil, fmt.Errorf("encode ECDSA signature: %w", err)
	}
	result := make([]byte, 0, mldsa87.SignatureSize+len(der))
	result = append(result, raw[:mldsa87.SignatureSize]...)
	return append(result, der...), nil
}

func (key *compositePublicKey) verify(message, signature []byte) error {
	if len(signature) <= mldsa87.SignatureSize || len(signature) > maxSignatureSize {
		return errors.New("invalid composite signature length")
	}
	digest := sha512.Sum384(message)
	if !mldsa87.Verify(&key.mldsa, message, []byte(compositeLabel), signature[:mldsa87.SignatureSize]) ||
		!ecdsa.VerifyASN1(&key.ecdsa, digest[:], signature[mldsa87.SignatureSize:]) {
		return errors.New("composite signature verification failed")
	}
	return nil
}
