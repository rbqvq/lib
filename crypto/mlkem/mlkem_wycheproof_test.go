// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mlkem_test

import (
	"bytes"
	"testing"

	"gitlab.com/CoiaPrant/lib/crypto/internal/mlkem"
	. "gitlab.com/CoiaPrant/lib/crypto/mlkem"
	"gitlab.com/CoiaPrant/lib/crypto/mlkem/mlkemtest"
	"gitlab.com/CoiaPrant/lib/testing/cryptotest/wycheproof"
)

func TestKeyGenWycheproof(t *testing.T) {
	for _, file := range []string{
		"mlkem_512_keygen_seed_test.json",
		// mlkem_768_keygen_seed_test omitted - no ML-KEM 768 support.
		// mlkem_1024_keygen_seed_test omitted - no ML-KEM 1024 support.
	} {
		var testdata wycheproof.MlkemKeygenSeedTestSchemaJson
		wycheproof.LoadVectorFile(t, file, &testdata)

		for _, tg := range testdata.TestGroups {
			for _, tv := range tg.Tests {
				t.Run(wycheproof.TestName(file, tv), func(t *testing.T) {
					t.Parallel()
					runKeyGenTest(t, tg.ParameterSet, tv)
				})
			}
		}
	}
}

func runKeyGenTest(t *testing.T, paramSet wycheproof.MLKEMKeyGenTestGroupParameterSet, tv wycheproof.MLKEMKeyGenTestGroupTestsElem) {
	t.Helper()

	seed := wycheproof.MustDecodeHex(tv.Seed)
	expectedEk := wycheproof.MustDecodeHex(tv.Ek)
	expectedDk := wycheproof.MustDecodeHex(tv.Dk)

	switch paramSet {
	case wycheproof.MLKEMKeyGenTestGroupParameterSetMLKEM512:
		dk, err := mlkem.NewDecapsulationKey512(seed)
		if err != nil {
			if tv.Result == "valid" {
				t.Fatalf("NewDecapsulationKey512: %v", err)
			}
			return
		}
		if !bytes.Equal(dk.Bytes(), seed) {
			t.Errorf("decapsulation key seed roundtrip mismatch")
		}
		ek := dk.EncapsulationKey()
		if !bytes.Equal(ek.Bytes(), expectedEk) {
			t.Errorf("encapsulation key mismatch")
		}
		if !bytes.Equal(mlkem.TestingOnlyExpandedBytes512(dk), expectedDk) {
			t.Errorf("expanded decapsulation key mismatch")
		}
		ek2, err := mlkem.NewEncapsulationKey512(expectedEk)
		if err != nil {
			t.Fatalf("NewEncapsulationKey512: %v", err)
		}
		if !bytes.Equal(ek2.Bytes(), expectedEk) {
			t.Errorf("encapsulation key roundtrip mismatch")
		}
		k, c := ek.Encapsulate()
		k2, err := dk.Decapsulate(c)
		if err != nil {
			t.Fatalf("Decapsulate: %v", err)
		}
		if !bytes.Equal(k, k2) {
			t.Errorf("encaps/decaps roundtrip key mismatch")
		}

	default:
		t.Fatalf("parameter set %s unsupported", paramSet)
	}
}

func TestMLKEMEncapsWycheproof(t *testing.T) {
	for _, file := range []string{
		"mlkem_512_encaps_test.json",
		// mlkem_768_encaps_test omitted - no ML-KEM 768 support.
		// mlkem_1024_encaps_test omitted - no ML-KEM 1024 support.
	} {
		var testdata wycheproof.MlkemEncapsTestSchemaJson
		wycheproof.LoadVectorFile(t, file, &testdata)

		for _, tg := range testdata.TestGroups {
			for _, tv := range tg.Tests {
				t.Run(wycheproof.TestName(file, tv), func(t *testing.T) {
					t.Parallel()
					runEncapsTest(t, tg.ParameterSet, tv)
				})
			}
		}
	}
}

func runEncapsTest(t *testing.T, paramSet wycheproof.MLKEMEncapsTestGroupParameterSet, tv wycheproof.MLKEMEncapsTestGroupTestsElem) {
	t.Helper()

	shouldPass := wycheproof.ShouldPass(t, tv.Result, tv.Flags, nil)
	ekBytes := wycheproof.MustDecodeHex(tv.Ek)
	m := wycheproof.MustDecodeHex(tv.M)
	expectedC := wycheproof.MustDecodeHex(tv.C)
	expectedK := wycheproof.MustDecodeHex(tv.K)

	switch paramSet {
	case wycheproof.MLKEMEncapsTestGroupParameterSetMLKEM512:
		ek, err := NewEncapsulationKey512(ekBytes)
		if err != nil {
			if shouldPass {
				t.Fatalf("NewEncapsulationKey512: %v", err)
			}
			return
		}
		if !bytes.Equal(ek.Bytes(), ekBytes) {
			t.Errorf("encapsulation key roundtrip mismatch")
		}
		k, c, err := mlkemtest.Encapsulate512(ek, m)
		if err != nil {
			if shouldPass {
				t.Fatalf("Encapsulate512: %v", err)
			}
			return
		}
		if !shouldPass {
			t.Errorf("Encapsulate512 unexpectedly succeeded")
			return
		}
		if !bytes.Equal(c, expectedC) {
			t.Errorf("ciphertext mismatch")
		}
		if !bytes.Equal(k, expectedK) {
			t.Errorf("shared key mismatch")
		}

	default:
		t.Fatalf("parameter set %s unsupported", paramSet)
	}
}

func TestMLKEMDecapsWycheproof(t *testing.T) {
	for _, file := range []string{
		"mlkem_512_test.json",
		// mlkem_768_test omitted - no ML-KEM 768 support.
		// mlkem_1024_test omitted - no ML-KEM 1024 support.
	} {
		var testdata wycheproof.MlkemTestSchemaJson
		wycheproof.LoadVectorFile(t, file, &testdata)

		for _, tg := range testdata.TestGroups {
			for _, tv := range tg.Tests {
				t.Run(wycheproof.TestName(file, tv), func(t *testing.T) {
					t.Parallel()
					runDecapsTest(t, tg.ParameterSet, tv)
				})
			}
		}
	}
}

func runDecapsTest(t *testing.T, paramSet wycheproof.MLKEMTestGroupParameterSet, tv wycheproof.MLKEMTestGroupTestsElem) {
	t.Helper()

	shouldPass := wycheproof.ShouldPass(t, tv.Result, tv.Flags, nil)
	seed := wycheproof.MustDecodeHex(tv.Seed)
	ciphertext := wycheproof.MustDecodeHex(tv.C)
	expectedK := wycheproof.MustDecodeHex(tv.K)

	switch paramSet {
	case wycheproof.MLKEMTestGroupParameterSetMLKEM512:
		dk, err := NewDecapsulationKey512(seed)
		if err != nil {
			if shouldPass {
				t.Fatalf("NewDecapsulationKey512: %v", err)
			}
			return
		}
		if !bytes.Equal(dk.Bytes(), seed) {
			t.Errorf("decapsulation key seed roundtrip mismatch")
		}
		if tv.Ek != nil {
			expectedEk := wycheproof.MustDecodeHex(*tv.Ek)
			if !bytes.Equal(dk.EncapsulationKey().Bytes(), expectedEk) {
				t.Errorf("encapsulation key mismatch")
			}
		}
		k, err := dk.Decapsulate(ciphertext)
		if err != nil {
			if shouldPass {
				t.Fatalf("Decapsulate: %v", err)
			}
			return
		}
		if shouldPass {
			if !bytes.Equal(k, expectedK) {
				t.Errorf("shared key mismatch: got %x, want %x", k, expectedK)
			}
			kFresh, cFresh := dk.EncapsulationKey().Encapsulate()
			kRT, err := dk.Decapsulate(cFresh)
			if err != nil {
				t.Fatalf("Decapsulate of fresh ciphertext: %v", err)
			}
			if !bytes.Equal(kFresh, kRT) {
				t.Errorf("encaps/decaps roundtrip key mismatch")
			}
		}

	default:
		t.Fatalf("parameter set %s unsupported", paramSet)
	}
}

func TestMLKEMSemiExpandedDecapsWycheproof(t *testing.T) {
	for _, file := range []string{
		"mlkem_512_semi_expanded_decaps_test.json",
		// mlkem_768_semi_expanded_decaps_test omitted - no ML-KEM 768 support.
		// mlkem_1024_semi_expanded_decaps_test omitted - no ML-KEM 1024 support.
	} {
		var testdata wycheproof.MlkemSemiExpandedDecapsTestSchemaJson
		wycheproof.LoadVectorFile(t, file, &testdata)

		for _, tg := range testdata.TestGroups {
			for _, tv := range tg.Tests {
				t.Run(wycheproof.TestName(file, tv), func(t *testing.T) {
					t.Parallel()
					runSemiExpandedDecapsTest(t, tg.ParameterSet, tv)
				})
			}
		}
	}
}

func runSemiExpandedDecapsTest(t *testing.T, paramSet wycheproof.MLKEMDecapsTestGroupParameterSet, tv wycheproof.MLKEMDecapsTestGroupTestsElem) {
	t.Helper()

	shouldPass := wycheproof.ShouldPass(t, tv.Result, tv.Flags, nil)
	dkBytes := wycheproof.MustDecodeHex(tv.Dk)
	ciphertext := wycheproof.MustDecodeHex(tv.C)

	switch paramSet {
	case wycheproof.MLKEMDecapsTestGroupParameterSetMLKEM512:
		dk, err := mlkem.TestingOnlyNewDecapsulationKey512(dkBytes)
		if err != nil {
			if shouldPass {
				t.Fatalf("TestingOnlyNewDecapsulationKey512: %v", err)
			}
			return
		}
		if !bytes.Equal(mlkem.TestingOnlyExpandedBytes512(dk), dkBytes) {
			t.Errorf("expanded decapsulation key roundtrip mismatch")
		}
		if want := wycheproof.MustDecodeHex(tv.Ek); !bytes.Equal(dk.EncapsulationKey().Bytes(), want) {
			t.Errorf("encapsulation key mismatch:\n got: %x\nwant: %x", dk.EncapsulationKey().Bytes(), want)
		}
		k, err := dk.Decapsulate(ciphertext)
		if err != nil {
			if shouldPass {
				t.Fatalf("Decapsulate: %v", err)
			}
			return
		}
		if !shouldPass {
			t.Errorf("Decapsulate unexpectedly succeeded")
			return
		}
		if tv.K == nil {
			t.Fatalf("Decapsulate succeeded but test vector has no expected K")
		}
		if want := wycheproof.MustDecodeHex(*tv.K); !bytes.Equal(k, want) {
			t.Errorf("shared key mismatch:\n got: %x\nwant: %x", k, want)
		}

	default:
		t.Fatalf("parameter set %s unsupported", paramSet)
	}
}
