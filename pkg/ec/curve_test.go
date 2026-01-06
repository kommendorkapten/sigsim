package ec

import (
	"crypto/elliptic"
	"math/big"
	"testing"

	"github.com/kommendorkapten/sigsim/pkg/field"
	"github.com/stretchr/testify/assert"
)

func TestPoint(t *testing.T) {
	var tests = []struct {
		p1, p2 Point
		eq     bool
	}{
		{
			p1: NewPointInt64(123, 345),
			p2: NewPointInt64(123, 345),
			eq: true,
		},
		{
			p1: NewPointInt64(123, 345),
			p2: NewPointInt64(123, 3),
			eq: false,
		},
		{
			p1: NewPointInt64(1, 345),
			p2: NewPointInt64(123, 345),
			eq: false,
		},
		{
			p1: NewPointInt64(1, 345),
			p2: NewPointInt64(123, 3),
			eq: false,
		},
	}

	for _, tc := range tests {
		var eq = tc.p1.Equal(tc.p2)

		if eq != tc.eq {
			t.Errorf("equality test failed: %+v vs %+v",
				tc.p1, tc.p2)
		}
	}
}

func TestNewCurve(t *testing.T) {
	var tests = []struct {
		f  int64
	}{
		{
			f:  5,
		},
		{
			f:  251,
		},
		{
			f:  25183,
		},
		{
			f:  57527,
		},
		{
			f:  3411011,
		},
		{
			f:  33480829,
		},
		{
			f:  33489583,
		},
		{
			f:  12864031,
		},
		{
			f:  114098711,
		},
		{
			f:  2095180127,
		},
	}

	for _, tc := range tests {
		c, err := NewCurve(field.NewFinite(
			big.NewInt(tc.f)),
			big.NewInt(2),
			big.NewInt(3),
		)

		assert.Nil(t, err)
		assert.NotNil(t, c)
	}
}

func TestDemoCurves(t *testing.T) {
	var c *Curve
	var want *Curve
	var err error

	want = DemoCurve25()
	c, err = NewCurve(want.F, want.A, want.B)
	assert.NoError(t, err)
	c.SetGenerator(want.G, want.N)
	assert.Equal(t, want.String(), c.String())

	want = DemoCurve33()
	c, err = NewCurve(want.F, want.A, want.B)
	assert.NoError(t, err)
	c.SetGenerator(want.G, want.N)
	assert.Equal(t, want.String(), c.String())

	want = NistP256()
	c, err = NewCurve(want.F, want.A, want.B)
	assert.NoError(t, err)
	c.SetGenerator(want.G, want.N)
	assert.Equal(t, want.String(), c.String())
}

func TestCurveAdd(t *testing.T) {
	t.Run("curve N 5 A 2 B 3", func(t *testing.T) {
		var c = Curve{
			F: field.NewFinite(big.NewInt(5)),
			A: big.NewInt(2),
			B: big.NewInt(3),
		}

		var tests = []struct {
			p, q, r Point
		}{
			{
				p: NewPointInt64(1, 4),
				q: NewPointInt64(3, 1),
				r: NewPointInt64(2, 0),
			},
			{
				p: NewPointInt64(1, 4),
				q: NewPointInt64(1, 4),
				r: NewPointInt64(3, 1),
			},
			{
				p: NewPointInt64(1, 4),
				q: NewPointInt64(1, 4),
				r: NewPointInt64(3, 1),
			},
			{
				p: NewPointInt64(2, 0),
				q: NewPointInt64(2, 0),
				r: Point{Inf: true},
			},
		}

		for _, tc := range tests {
			var r = c.Add(tc.p, tc.q)
			var eq = tc.r.Equal(r)

			assert.True(t, eq, "Add point failed")

			if !c.Valid(r) {
				panic(r)
			}
		}
	})

	t.Run("curve N 2773 A 4 B 4", func(t *testing.T) {
		var c = Curve{
			F: field.NewFinite(big.NewInt(2773)),
			A: big.NewInt(4),
			B: big.NewInt(4),
		}

		var tests = []struct {
			p, q, r Point
		}{
			{
				p: NewPointInt64(1, 3),
				q: NewPointInt64(1, 3),
				r: NewPointInt64(1771, 705),
			},
		}

		for _, tc := range tests {
			var r = c.Add(tc.p, tc.q)
			var eq = tc.r.Equal(r)

			assert.True(t, eq, "Add point failed")

			if !c.Valid(r) {
				panic(r)
			}
		}
	})

	t.Run("curve N 2773 A 0 B 73", func(t *testing.T) {
		var c = Curve{
			F: field.NewFinite(big.NewInt(2773)),
			A: big.NewInt(0),
			B: big.NewInt(73),
		}

		var tests = []struct {
			p, q, r Point
		}{
			{
				p: NewPointInt64(2, 9),
				q: NewPointInt64(3, 10),
				r: NewPointInt64(2769, 2770),
			},
		}

		for _, tc := range tests {
			var r = c.Add(tc.p, tc.q)
			var eq = tc.r.Equal(r)

			assert.True(t, eq, "Add point failed")
			if !c.Valid(r) {
				panic(r)
			}
		}
	})

	t.Run("curve N 11 A 1 B 6", func(t *testing.T) {
		var c = Curve{
			F: field.NewFinite(big.NewInt(11)),
			A: big.NewInt(1),
			B: big.NewInt(6),
		}

		var tests = []struct {
			p, q, r Point
		}{
			{
				p: NewPointInt64(2, 4),
				q: NewPointInt64(2, 7),
				r: Point{Inf: true},
			},
		}

		for _, tc := range tests {
			var r = c.Add(tc.p, tc.q)
			var eq = tc.r.Equal(r)

			assert.True(t, eq, "Add point failed")
			if !c.Valid(r) {
				panic(r)
			}
		}
	})

	t.Run("curve N 25698457 A 2 B 3", func(t *testing.T) {
		var c = Curve{
			F: field.NewFinite(big.NewInt(25698457)),
			A: big.NewInt(2),
			B: big.NewInt(3),
		}

		var tests = []struct {
			p, q, r Point
		}{
			{
				p: NewPointInt64(11734117, 14055369),
				q: NewPointInt64(11734117, 14055369),
				r: NewPointInt64(6501286, 10291724),
			},
			{
				p: NewPointInt64(11734117, 14055369),
				q: Point{Inf: true},
				r: NewPointInt64(11734117, 14055369),
			},
			{
				p: Point{Inf: true},
				q: NewPointInt64(11734117, 14055369),
				r: NewPointInt64(11734117, 14055369),
			},
		}

		for _, tc := range tests {
			var r = c.Add(tc.p, tc.q)
			var eq = tc.r.Equal(r)

			assert.True(t, eq, "Add point failed")

			if !c.Valid(r) {
				panic(r)
			}
		}
	})
}

func TestScalarM(t *testing.T) {
	t.Run("curve N 5 A 2 B 3", func(t *testing.T) {
		var c = Curve{
			F: field.NewFinite(big.NewInt(5)),
			A: big.NewInt(2),
			B: big.NewInt(3),
		}

		var tests = []struct {
			p, r Point
			k    int64
		}{
			{
				p: NewPointInt64(1, 4),
				r: NewPointInt64(1, 4),
				k: 1,
			},
			{
				p: NewPointInt64(1, 4),
				r: NewPointInt64(3, 1),
				k: 2,
			},
			{
				p: NewPointInt64(1, 4),
				r: NewPointInt64(2, 0),
				k: 3,
			},
			{
				p: NewPointInt64(1, 4),
				r: NewPointInt64(3, 4),
				k: 4,
			},
		}

		for _, tc := range tests {
			var r = c.ScalarM(big.NewInt(tc.k), tc.p)

			assert.True(t, tc.r.Equal(r), "Failed scalar")

			// Verify repeatable add gives the same answer
			r = Point{Inf: true}
			for range tc.k {
				r = c.Add(r, tc.p)
			}

			assert.True(t, tc.r.Equal(r), "Failed add")
		}
	})

	t.Run("curve N 2773 A 4 B 4", func(t *testing.T) {
		var c = Curve{
			F: field.NewFinite(big.NewInt(2773)),
			A: big.NewInt(4),
			B: big.NewInt(4),
		}

		var tests = []struct {
			p, r Point
			k    int64
		}{
			{
				p: NewPointInt64(1, 3),
				r: NewPointInt64(1771, 705),
				k: 2,
			},
			{
				p: NewPointInt64(1, 3),
				r: Point{Inf: true},
				k: 0,
			},
		}

		for _, tc := range tests {
			var r = c.ScalarM(big.NewInt(tc.k), tc.p)

			assert.True(t, tc.r.Equal(r), "Add point failed")
		}
	})

	t.Run("test commutative", func(t *testing.T) {
		var c *Curve
		var err error

		c, err = NewCurve(field.NewFinite(big.NewInt(2767)),
			big.NewInt(-3 + 2767),
			big.NewInt(4),
		)
		assert.Nil(t, err)

		var g = c.RandomPoint()
		var d1, d2 *big.Int

		// Generate two random d values (take the x coordinate from
		// two points)
		d1 = c.RandomPoint().X
		for {
			d2 = c.RandomPoint().X

			if d1 != d2 {
				break
			}
		}
		var g1 = c.ScalarM(d1, c.ScalarM(d2, g))
		var g2 = c.ScalarM(d2, c.ScalarM(d1, g))

		assert.Equal(t, g1, g2)
	})
}

func TestNistP256(t *testing.T) {
	var got = NistP256()
	var want = elliptic.P256().Params()
	var eq int

	eq = want.P.Cmp(got.F.P())
	assert.Zero(t, eq)

	eq = want.N.Cmp(got.N)
	assert.Zero(t, eq)

	eq = want.B.Cmp(got.B)
	assert.Zero(t, eq)

	eq = want.Gx.Cmp(got.G.X)
	assert.Zero(t, eq)

	eq = want.Gy.Cmp(got.G.Y)
	assert.Zero(t, eq)
}
