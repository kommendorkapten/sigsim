// Package ec implements arithmetic on an elliptic curve over a finite field.
package ec

import (
	"crypto/rand"
	"fmt"
	"math/big"

	"github.com/kommendorkapten/sigsim/pkg/field"
)

var Parallel int64 = 4

// Point represents a point on a curve.
// If the point is the identity element, Inf is set to true.
type Point struct {
	X   *big.Int
	Y   *big.Int
	Inf bool
}

func NewPointInt64(x, y int64) Point {
	return Point{
		X: big.NewInt(x),
		Y: big.NewInt(y),
	}
}

// Equal test if two points are qual.
func (p *Point) Equal(cmp Point) bool {
	if p.X == nil ||
		p.Y == nil ||
		cmp.X == nil ||
		cmp.Y == nil {
		// This can only happen if at least one point is the
		// infinity

		if !p.Inf {
			return false
		}
		return p.Inf == cmp.Inf
	}

	if p.X.Cmp(cmp.X) != 0 {
		return false
	}

	if p.Y.Cmp(cmp.Y) != 0 {
		return false
	}

	return p.Inf == cmp.Inf
}

// Curve represents an elliptic curve over a finite field satisfying
// the following equation Y^2 = X^3 + ax + b
type Curve struct {
	F  *field.Finite
	A  *big.Int // A parameter
	B  *big.Int // B parameter
	G  Point    // Generator point
	N  *big.Int // Order of the generator point
	BS int      // Bitsize of the underlying cyclic group
}

func (c *Curve) String() string {
	return fmt.Sprintf("%v %v %v %+v %v %d",
		c.F.P(),
		c.A,
		c.B,
		c.G,
		c.N,
		c.BS,
	)
}

// DemoCurve25 is a simple curve over a field of bitlength 25.
// Cofactor is 1.
func DemoCurve25() *Curve {
	return &Curve{
		F: field.NewFinite(big.NewInt(33489583)),
		A: big.NewInt(-3 + 33489583),
		B: big.NewInt(3411011),
		G: Point{
			X: big.NewInt(12272011),
			Y: big.NewInt(8490180),
		},
		N: big.NewInt(33480829),
		BS: 25,
	}
}

func DemoCurve33() *Curve {
	return &Curve{
		F: field.NewFinite(big.NewInt(6978607847)),
		A: big.NewInt(-3 + 6978607847),
		B: big.NewInt(171221),
		G: Point{
			X: big.NewInt(4144892664),
			Y: big.NewInt(1566246518),
		},
		N: big.NewInt(6978671083),
		BS: 33,
	}
}

func NistP256() *Curve {
	var p  = "ffffffff00000001000000000000000000000000ffffffffffffffffffffffff"
	// -3 written in a funny way
	var a  = "ffffffff00000001000000000000000000000000fffffffffffffffffffffffc"
	var b  = "5ac635d8aa3a93e7b3ebbd55769886bc651d06b0cc53b0f63bce3c3e27d2604b"
	var gx = "6b17d1f2e12c4247f8bce6e563a440f277037d812deb33a0f4a13945d898c296"
	var gy = "4fe342e2fe1a7f9b8ee7eb4a7c0f9e162bce33576b315ececbb6406837bf51f5"
	var o  = "ffffffff00000000ffffffffffffffffbce6faada7179e84f3b9cac2fc632551"
	var z1 = new(big.Int)
	var z2 = new(big.Int)
	var c *Curve
	var ok bool
	var err error

	_, ok = z1.SetString(p, 16)
	var f = field.NewFinite(z1)

	_, ok = z1.SetString(a, 16)
	if !ok {
		panic(a)
	}
	_, ok = z2.SetString(b, 16)
	if !ok {
		panic(b)
	}

	c, err = NewCurve(f, z1, z2)
	if err != nil {
		panic(err)
	}

	_, ok = z1.SetString(gx, 16)
	if !ok {
		panic(gx)
	}
	_, ok = z2.SetString(gy, 16)
	if !ok {
		panic(gy)
	}

	var pt = Point{
		X: new(big.Int).Set(z1),
		Y: new(big.Int).Set(z2),
	}

	_, ok = z1.SetString(o, 16)
	if !ok {
		panic(o)
	}
	err = c.SetGenerator(pt, z1)
	if err != nil {
		panic(err)
	}

	return c
}

// NewCurve returns a Weierstrass curve over the finite field, using the
// provided a and b parameters. A should be -3. If the curve's
// discriminant is zero, an error is returned.
func NewCurve(f *field.Finite, a, b *big.Int) (*Curve, error) {
	if !f.Element(a) {
		return nil, fmt.Errorf(
			"a: %d is not an element of provided field",
			a,
		)
	}

	if !f.Element(b) {
		return nil, fmt.Errorf(
			"b: %d is not an element of provided field",
			b,
		)
	}

	var c = &Curve{
		F:  f,
		A:  new(big.Int).Set(a),
		B:  new(big.Int).Set(b),
	}
	// The discriminant must be non-zero
	var discriminant = c.Discriminant()
	if discriminant.BitLen() == 0 {
		return nil, fmt.Errorf(
			"provided parameters are not valid, a:%d b:%d",
			a, b,
		)
	}

	return c, nil
}

func (c *Curve) SetGenerator(g Point, n *big.Int) error {
	if !c.Valid(g) {
		return fmt.Errorf("invalid point %+v", g)
	}

	c.G = g
	c.N = new(big.Int).Set(n)
	c.BS = n.BitLen()

	return nil
}

// Discriminant computes the discriminant of the curve.
// nolint: lll
// nolint: revive
// Discriminant is 4a^3 + 27b^2
// See https://math.stackexchange.com/questions/1653368/discriminant-of-elliptic-curves
// for more details.
func (c *Curve) Discriminant() *big.Int {
	var discriminant big.Int
	var p big.Int
	p.Set(c.A)

	p.Exp(&p, big.NewInt(3), nil)
	discriminant.Mul(big.NewInt(4), &p)
	p.Set(c.B)
	p.Exp(&p, big.NewInt(2), nil)
	p.Mul(big.NewInt(27), &p)
	discriminant.Add(&discriminant, &p)

	return &discriminant
}

// RandomPoint returns a random point on the curve.
func (c *Curve) RandomPoint() Point {
	var rem = new(big.Int)
	var p Point
	var err error

	rem.Mod(c.F.P(), big.NewInt(4))
	if rem.Int64() != 3 {
		// Can not calculate square root on this prime field.
		panic(c.F.P())
	}

	for {
		p.X, err = rand.Int(rand.Reader, c.F.P())
		if err != nil {
			panic(err)
		}
		p.Y, err = c.Y(p.X)
		if err != nil {
			continue
		}

		if c.Valid(p) {
			return p
		}
	}
}

// Y returns the (positive) y coordinate on the curve for a given x
// coordinate. If x is not on the curve, an error is returned.
func (c *Curve) Y(x *big.Int) (*big.Int, error) {
	// Y^2 = X^3 + ax + b
	var y *big.Int
	var rhs = c.F.Exponentiate(x, big.NewInt(3))
	var err error

	rhs = c.F.Add(rhs, c.F.Multiply(c.A, x))
	rhs = c.F.Add(rhs, c.B)

	y, err = c.F.Sqrt(rhs)
	if err != nil {
		var msg = "x: %s does not appear to be on the curve %w"

		return nil, fmt.Errorf(msg, x, err)
	}

	return y, nil
}

// Add two points together and returns the resulting point.
// If p and q are the some point, p is doubled.
func (c *Curve) Add(p, q Point) Point {
	var r Point
	var m *big.Int
	var inv *big.Int
	var neg = new(big.Int)
	var err error

	if p.Inf {
		return q
	}

	if q.Inf {
		return p
	}

	if p.Equal(q) {
		m = c.F.Multiply(big.NewInt(3), c.F.Multiply(p.X, p.X))
		m = c.F.Add(m, c.A)
		inv = c.F.Multiply(big.NewInt(2), p.Y)

		inv, err = c.F.Inverse(inv)
		if err != nil {
			// infinite slope
			return Point{Inf: true}
		}
	} else {
		m = c.F.Add(q.Y, neg.Neg(p.Y))
		inv = c.F.Add(q.X, neg.Neg(p.X))
		inv, err = c.F.Inverse(inv)
		if err != nil {
			// infinite slope
			return Point{Inf: true}
		}
	}
	m = c.F.Multiply(m, inv)

	r.X = c.F.Multiply(m, m)
	r.X = c.F.Add(r.X, neg.Neg(p.X))
	r.X = c.F.Add(r.X, neg.Neg(q.X))

	r.Y = c.F.Add(p.X, neg.Neg(r.X))
	r.Y = c.F.Multiply(r.Y, m)
	r.Y = c.F.Add(r.Y, neg.Neg(p.Y))

	return r
}

// ScalarM calculates the scalar multiplication of a point.
// This function is the meat of ecdsa. Solving the inverse:
// xP = P' for a known P and P' is the discrete logarithm problem for
// elliptic curves.
func (c *Curve) ScalarM(k *big.Int, p Point) Point {
	var r = Point{Inf: true}

	for b := range c.F.BitLen() {
		if k.Bit(b) == 1 {
			r = c.Add(r, p)
		}

		p = c.Add(p, p)
	}

	return r
}

// Valid returns true if the provided point is a valid curve point.
func (c *Curve) Valid(p Point) bool {
	if p.Inf {
		return true
	}

	var lhs = c.F.Exponentiate(p.Y, big.NewInt(2))
	var rhs = c.F.Exponentiate(p.X, big.NewInt(3))
	rhs = c.F.Add(rhs, c.F.Multiply(c.A, p.X))
	rhs = c.F.Add(rhs, c.B)
	var eq = lhs.Cmp(rhs)

	return eq == 0
}
