// Package field implements various fields (algebraic structures).
// I.e a set with four operations: addition, subtraction, multiplication
// and division.
package field

import (
	"fmt"
	"math/big"
)

var (
	zero = big.NewInt(0)
	one  = big.NewInt(1)
)

// Finite defines a finite prime field.
// For simplicity it's using a 64bit integer.
// Internal calculations are done using big.Int to avoid any overflows.
type Finite struct {
	p  *big.Int // Order of the finite field
}

// NewFinite initializes and returns a finite field.
func NewFinite(p *big.Int) *Finite {
	return &Finite{
		p:  new(big.Int).Set(p),
	}
}

// P returns the order of the finit field.
func (f *Finite) P() *big.Int {
	return new(big.Int).Set(f.p)
}

// BitLen returns the bit length of the prime field
func (f *Finite) BitLen() int {
	return f.p.BitLen()
}

// Element returns true if the provided element is a member of the field.
// Negative numbers are not considered path of the group, only the canonical
// representation are considered withhin the group.
func (f Finite) Element(i *big.Int) bool {
	if i.Sign() < 0 {
		return false
	}
	if i.Cmp(f.p) < 0 {
		return true
	}

	return false
}

// Canonicalize returns the canonical representation of an element.
// The canonical representation is always positive and mod P.
func (f Finite) Canonicalize(i *big.Int) *big.Int {
	i.Mod(i, f.p)
	return i
}

// Add to elements and return the canonicalize result.
func (f Finite) Add(i, j *big.Int) *big.Int {
	var z big.Int

	z.Add(i, j)
	return f.Canonicalize(&z)
}

// Multiply two elements and return the result.
func (f Finite) Multiply(i, j *big.Int) *big.Int {
	var z big.Int

	z.Mul(i, j)
	return f.Canonicalize(&z)
}

// Inverse computes the multiplicative inverse of i mod n
// nolint: lll
// nolint: revive
// See https://en.wikipedia.org/wiki/Extended_Euclidean_algorithm#Computing_multiplicative_inverses_in_modular_structures
// for reference.
func (f Finite) Inverse(i *big.Int) (*big.Int, error) {
	var t = big.NewInt(0)
	var r big.Int
	r.Set(f.p)
	var newT = big.NewInt(1)
	var newR big.Int
	newR.Mod(i, f.p)
	var q big.Int
	var tmp big.Int

	for newR.BitLen() != 0 {
		q.Div(&r, &newR)

		tmp.Mul(&q, newT)
		tmp.Sub(t, &tmp)
		t.Set(newT)
		newT.Set(&tmp)

		tmp.Mul(&q, &newR)
		tmp.Sub(&r, &tmp)
		r.Set(&newR)
		newR.Set(&tmp)
	}

	if r.Cmp(one) > 0 {
		return big.NewInt(0), fmt.Errorf("%d is not invertible", i)
	}

	return f.Canonicalize(t), nil
}


// Exponentiate raises i to the power of j mod n.
func (f Finite) Exponentiate(i, j *big.Int) *big.Int {
	var r = big.NewInt(1)

	if !f.Element(i) {
		panic(i)
	}

	if !f.Element(j) {
		panic(j)
	}

	for b := range f.p.BitLen() {
		if j.Bit(b) == 1 {
			r = f.Multiply(r, i)
		}

		i = f.Multiply(i, i)
	}

	return f.Canonicalize(r)
}

// Sqrt computes the square root of i in this field.
// This operation only works if N is congruent 3 mod 4.
// The sqrt are +/- the returned value.
// If the field is over a number not congruent 3 mod 4, or i is not square
// mod N, an error is returned.
func (f Finite) Sqrt(i *big.Int) (*big.Int, error) {
	if i.BitLen() == 0 {
		return big.NewInt(0), nil
	}

	if !f.Element(i) {
		panic(i)
	}

	var rem big.Int
	rem.Mod(f.p, big.NewInt(4))
	if rem.Int64() != 3 {
		return big.NewInt(0), fmt.Errorf("Sqrt not implemented for this field n: %d", f.p)
	}

	// This is not trivial. But we know (= should be read as congruent
	// mod N):
	// * P = 3 mod 4
	// * i^(p-1) = 1 (Fermat's little theorem)
	// Now let x = i^((p+1)/4), then:
	// x^4 = i^(p+1) = i^2 * i^(p-1) = i^2
	// This implies (x^2 + i)(x^2 - i) = 0
	// and so the square root of i is +/- x
	var e big.Int
	e.Add(f.p, big.NewInt(1))
	// This works as P is congruent 3 mod 4
	e.Div(&e, big.NewInt(4))
	var x = f.Exponentiate(i, &e)
	// if i has a square root, x^2 = i, verify
	var j = f.Multiply(x, x)

	if i.Cmp(j) == 0 {
		return f.Canonicalize(x), nil
	}

	return big.NewInt(0), fmt.Errorf("%d is not a square mod %d", i, f.p)
}
