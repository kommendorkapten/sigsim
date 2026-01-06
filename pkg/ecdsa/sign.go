// Package ecdsa implements ECDSA signing.
package ecdsa

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"math/big"

	"github.com/kommendorkapten/sigsim/pkg/ec"
	"github.com/kommendorkapten/sigsim/pkg/field"
)

// PrivateKey on an elliptic curve.
type PrivateKey struct {
	Pub *PublicKey
	D   *big.Int
}

// PublicKey for a key on an elliptic curve.
type PublicKey struct {
	C *ec.Curve
	P ec.Point
}

var errInvK = errors.New("invalid k for given curve")

func generateKey(c *ec.Curve, d *big.Int) *PrivateKey {
	var pub = PublicKey{
		C: c,
		P: c.ScalarM(d, c.G),
	}
	var p = PrivateKey{
		Pub: &pub,
		D:   new(big.Int).Set(d),
	}

	return &p
}

// GenerateKey returns a randomly generated private key on the provided curve.
func GenerateKey(c *ec.Curve, r io.Reader) (*PrivateKey, error) {
	var max = c.N

	for {
		var d *big.Int
		var err error

		d, err = rand.Int(r, max)
		if err != nil {
			return nil, fmt.Errorf("failed to generate random number %w", err)
		}

		if d.BitLen() > 0 {
			return generateKey(c, d), nil
		}
	}
}

// Sign a message. Returned is the r and s values.
// This should be updated to use hedged ECDSA per
// https://datatracker.ietf.org/doc/html/draft-irtf-cfrg-det-sigs-with-noise-04#section-4
func Sign(r io.Reader, p *PrivateKey, h []byte) (*big.Int, *big.Int, error) {
	var k *big.Int

	for {
		var err error

		k, err = rand.Int(r, p.Pub.C.N)
		if err != nil {
			var z = big.NewInt(0)
			return z, z, fmt.Errorf("failed generate random number %w", err)
		}

		if k.BitLen() > 0 {
			break
		}
	}

	return RawSign(p, k, h)
}

// Calculate a signature given a k and a digest:
// z = h truncated to the curve's bitlength
// p = k*G
// r = p.X mod N
// s = (z + r*d)/k mod N
// If r is congruent to 0 mod N, error is returned
// If k does not invertible mod N, error is returned
// If s is 0, error is returned
// The signature pair (r, s) is returned.
func RawSign(pk *PrivateKey, k *big.Int, h []byte) (*big.Int, *big.Int, error) {
	var r, s, z, inv *big.Int
	// Signatures are computed mod N
	var sf = field.NewFinite(pk.Pub.C.N)
	var p ec.Point
	var err error

	z = truncate(h, pk.Pub.C.BS)
	sf.Canonicalize(z)
	p = pk.Pub.C.ScalarM(k, pk.Pub.C.G)

	if p.Inf {
		z.SetInt64(0)
		return z, z, errInvK
	}

	if r = sf.Canonicalize(p.X); r.BitLen() == 0 {
		z.SetInt64(0)
		return z, z, errInvK
	}

	// This shouldn't happen if N is prime
	if inv, err = sf.Inverse(k); err != nil {
		z.SetInt64(0)
		return z, z, errInvK
	}

	s = sf.Multiply(inv, sf.Add(z, sf.Multiply(r, pk.D)))
	if s.BitLen() == 0 {
		z.SetInt64(0)
		return z, z, errInvK
	}

	return r, s, nil
}

// Verify a signature (r and s) for a given message.
func Verify(pub *PublicKey, r, s *big.Int, h []byte) bool {
	var z *big.Int
	var u1, u2, inv *big.Int
	// Signatures are compute mod N
	var sf = field.NewFinite(pub.C.N)
	var cp ec.Point
	var one = big.NewInt(1)
	var err error

	// Public key must not be the identity element
	if pub.P.Inf {
		return false
	}
	// Point must be on the curve
	if !pub.C.Valid(pub.P) {
		return false
	}
	// order * point must be the identity element
	var q = pub.C.ScalarM(pub.C.N, pub.P)
	if !q.Inf {
		return false
	}

	// Public key is valid, verify the signature
	// r and s must be in (0, N)
	if (r.Cmp(one) < 1) || !(r.Cmp(pub.C.N) < 0) {
		return false
	}

	if (s.Cmp(one) < 1) || !(s.Cmp(pub.C.N) < 0) {
		return false
	}

	z = truncate(h, pub.C.BS)
	sf.Canonicalize(z)

	inv, err = sf.Inverse(s)
	if err != nil {
		return false
	}

	u1 = sf.Multiply(z, inv)
	u2 = sf.Multiply(r, inv)

	cp = pub.C.Add(pub.C.ScalarM(u1, pub.C.G), pub.C.ScalarM(u2, pub.P))
	if cp.Inf {
		return false
	}

	// Signature is valid if cp.X is congruent to r mod N
	// cp is calculated over the curve of order P which may be higher
	// than the sub-field N
	eq := sf.Canonicalize(cp.X).Cmp(r)

	return eq == 0
}

func solve(c *ec.Curve, r, s1, s2 *big.Int, h1, h2 []byte) (*big.Int, error) {
	// k = (z2 - z1) / (s2 - s1)
	// d = (s1k - z1) / r
	var z1 = truncate(h1, c.BS)
	var z2 = truncate(h2, c.BS)
	var sf = field.NewFinite(c.N)
	var neg = new(big.Int)

	z1 = sf.Canonicalize(z1)
	z2 = sf.Canonicalize(z2)

	var inv, err = sf.Inverse(sf.Add(s2, neg.Neg(s1)))
	if err != nil {
		z1.SetInt64(0)
		return z1, fmt.Errorf("could not inverese s2 - s1: %w", err)
	}

	var k = sf.Multiply(sf.Add(z2, neg.Neg(z1)), inv)

	inv, err = sf.Inverse(r)
	if err != nil {
		z1.SetInt64(0)
		return z1, fmt.Errorf("could not inverse r: %w", err)
	}

	var d1 = sf.Multiply(sf.Add(sf.Multiply(s1, k), neg.Neg(z1)), inv)
	var d2 = sf.Multiply(sf.Add(sf.Multiply(s2, k), neg.Neg(z2)), inv)

	var eq = d1.Cmp(d2)
	if eq != 0 {
		z1.SetInt64(0)
		return z1, fmt.Errorf("could not compute d: %s != %s",
			d1, d2)
	}

	return d1, nil
}

// Truncate treats b as a big endian integer.
// Returns b's most significant bits.
func truncate(b []byte, bs int) *big.Int {
	var z = new(big.Int)
	var nb = (bs + 7) / 8
	var rem = uint((8 - (bs % 8)) % 8)

	// This will panic if len(b) < nb
	z.SetBytes(b[:nb])

	if rem > 0 {
		// Rotate right to get rid of the extra bits
		z.Rsh(z, rem)
	}

	return z
}
