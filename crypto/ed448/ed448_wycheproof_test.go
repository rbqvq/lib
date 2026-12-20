package ed448_test

import (
	"encoding/asn1"
	"fmt"
	"testing"

	"gitlab.com/CoiaPrant/lib/crypto/ed448"
	"gitlab.com/CoiaPrant/lib/testing/cryptotest/wycheproof"
)

// ed448OID is the id-Ed448 object identifier from RFC 8410, Section 3.
var ed448OID = asn1.ObjectIdentifier{1, 3, 101, 113}

// parseSPKIPub parses a DER-encoded SubjectPublicKeyInfo for an Ed448 key.
//
// crypto/x509 does not implement Ed448 yet (x509.ParsePKIXPublicKey returns
// "unknown public key algorithm"), so do the minimal ASN.1 decoding here.
func parseSPKIPub(p []byte) (*ed448.PublicKey, error) {
	var spki struct {
		Alg struct {
			Algorithm  asn1.ObjectIdentifier
			Parameters asn1.RawValue `asn1:"optional"`
		}
		PublicKey asn1.BitString
	}
	rest, err := asn1.Unmarshal(p, &spki)
	if err != nil {
		return nil, err
	}
	if len(rest) != 0 {
		return nil, fmt.Errorf("trailing data after SubjectPublicKeyInfo")
	}
	if !spki.Alg.Algorithm.Equal(ed448OID) {
		return nil, fmt.Errorf("unexpected public key algorithm %v", spki.Alg.Algorithm)
	}
	if spki.PublicKey.BitLength != 8*ed448.PublicKeySize {
		return nil, fmt.Errorf("unexpected public key size %d bits", spki.PublicKey.BitLength)
	}
	return ed448.NewPublicKey(spki.PublicKey.Bytes)
}

func TestEd448Wycheproof(t *testing.T) {
	file := "ed448_test.json"
	var testdata wycheproof.EddsaVerifySchemaV1Json
	wycheproof.LoadVectorFile(t, file, &testdata)

	for tgIdx, tg := range testdata.TestGroups {
		pubkey, err := parseSPKIPub(wycheproof.MustDecodeHex(tg.PublicKeyDer))
		if err != nil {
			t.Fatalf("test group %d invalid DER encoded public key: %v", tgIdx+1, err)
		}

		for _, tv := range tg.Tests {
			t.Run(wycheproof.TestName(file, tv), func(t *testing.T) {
				t.Parallel()

				got := ed448.Verify(
					pubkey, wycheproof.MustDecodeHex(tv.Msg), wycheproof.MustDecodeHex(tv.Sig))
				want := wycheproof.ShouldPass(t, tv.Result, tv.Flags, nil)
				if got != want {
					t.Errorf("Verify wanted success: %t", want)
				}
			})
		}
	}
}
