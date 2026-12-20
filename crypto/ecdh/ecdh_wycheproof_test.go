// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
package ecdh_test

import (
	"bytes"
	"testing"

	"gitlab.com/CoiaPrant/lib/crypto/ecdh"
	"gitlab.com/CoiaPrant/lib/testing/cryptotest/wycheproof"
)

func TestX448ECDHWycheproof(t *testing.T) {
	flagsShouldPass := map[string]bool{
		"Twist":                  true,
		"SmallPublicKey":         false,
		"LowOrderPublic":         false,
		"ZeroSharedSecret":       false,
		"NonCanonicalPublic":     true,
		"SpecialPublicKey":       true,
		"EdgeCaseMultiplication": true,
		"EdgeCaseShared":         true,
		"Ktv":                    true,
	}

	file := "x448_test.json"
	var testdata wycheproof.XdhCompSchemaV1Json
	wycheproof.LoadVectorFile(t, file, &testdata)

	for _, tg := range testdata.TestGroups {
		if tg.Curve != "curve448" {
			continue
		}

		for _, tv := range tg.Tests {
			testName := wycheproof.TestName(file, tv)
			tv := ecdhWycheproofTV{
				tcID:    tv.TcId,
				comment: tv.Comment,
				flags:   tv.Flags,
				result:  tv.Result,
				public:  tv.Public,
				private: tv.Private,
				shared:  tv.Shared,
			}
			t.Run(testName, func(t *testing.T) {
				t.Parallel()
				runECDHWycheproofTest(t, ecdh.X448(), 56, flagsShouldPass, tv, ecdh.X448().NewPublicKey)
			})
		}
	}
}

// ecdhWycheproofTV is a representation of one ECDH Wycheproof test vector.
type ecdhWycheproofTV struct {
	tcID    int
	comment string
	flags   []string
	result  wycheproof.Result
	public  string
	private string
	shared  string
}

// runECDHWycheproofTest runs one ECDH Wycheproof test vector.
func runECDHWycheproofTest(
	t *testing.T,
	curve ecdh.Curve,
	expectedKeySize int,
	flagsShouldPass map[string]bool,
	tv ecdhWycheproofTV,
	parsePub func([]byte) (*ecdh.PublicKey, error)) {
	t.Helper()

	shouldPass := wycheproof.ShouldPass(t, tv.result, tv.flags, flagsShouldPass)

	pub, err := parsePub(wycheproof.MustDecodeHex(tv.public))
	if err != nil {
		if shouldPass {
			t.Errorf("parsePub: %v", err)
		}
		return
	}

	privBytes := wycheproof.MustDecodeHex(tv.private)
	priv, err := curve.NewPrivateKey(privBytes)
	if err != nil {
		if shouldPass && len(privBytes) == expectedKeySize {
			t.Errorf("NewPrivateKey: %v", err)
		}
		return
	}

	x, err := priv.ECDH(pub)
	if err != nil {
		if shouldPass {
			t.Fatalf("ECDH: %v", err)
		}
		return
	}

	shared := wycheproof.MustDecodeHex(tv.shared)
	if shouldPass {
		if !bytes.Equal(shared, x) {
			t.Errorf("ECDH = %x, want %x", x, shared)
		}
	} else if tv.result == "invalid" {
		// For invalid inputs, a correct ECDH result is a test failure.
		if bytes.Equal(shared, x) {
			t.Errorf("ECDH = %x, want anything else", x)
		}
	}
}
