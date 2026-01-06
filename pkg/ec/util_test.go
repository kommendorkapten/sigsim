package ec


// func TestPointsOnCurve(t *testing.T) {
// 	var c = Curve{
// 		F: field.NewFinite(5),
// 		A: 2,
// 		B: 3,
// 	}
// 	var exp = []Point{
// 		{Inf: true},
// 		{X: 1, Y: 1},
// 		{X: 1, Y: 4},
// 		{X: 2, Y: 0},
// 		{X: 3, Y: 1},
// 		{X: 3, Y: 4},
// 		{X: 4, Y: 0},
// 	}
// 	var got = c.Points()

// 	assert.ElementsMatch(t, exp, got, "wrong number of points")

// 	for _, e := range exp {
// 		var found = false

// 		for _, g := range got {
// 			if e == g {
// 				found = true

// 				break
// 			}
// 		}

// 		if !found {
// 			t.Errorf("failed to find point %+v", e)
// 		}
// 	}

// 	c = Curve{
// 		F: field.NewFinite(101),
// 		A: 0,
// 		B: 73,
// 	}
// 	got = c.Points()
// 	assert.Equal(t, 102, len(got), "wrong number of points")

// 	c = Curve{
// 		F: field.NewFinite(71),
// 		A: -1,
// 		B: 0,
// 	}
// 	got = c.Points()
// 	assert.Equal(t, 72, len(got), "wrong number of points")
// }

// func TestOrder(t *testing.T) {
// 	t.Parallel()
// 	t.Run("curve_263_2_3", func(t *testing.T) {
// 		t.Parallel()
// 		var c = Curve{
// 			F: field.NewFinite(263),
// 			A: 2,
// 			B: 3,
// 		}
// 		var order = c.Order()
// 		var want = int64(270)
// 		assert.Equal(t, want, order, "wrong number of points")

// 		// Now use a "bad" genertor (order 9)
// 		var g = Point{X: 60, Y: 48}
// 		var orderG = c.OrderOf(g)
// 		want = 9
// 		assert.Equal(t, want, orderG, "wrong order of sub-group")
// 		assert.Equal(t, int64(0), order % orderG, "sub-group's order must divide curve's point group order")
// 	})

// 	t.Run("curve_19_0_7", func(t *testing.T) {
// 		t.Parallel()

// 		var c = Curve{
// 			F: field.NewFinite(19),
// 			A: 0,
// 			B: 7,
// 		}
// 		// Test cardinality first
// 		var order = len(c.Points())
// 		assert.Equal(t, 12, order, "wrong number of points")
// 	})

// 	t.Run("curve_33489583_-3_3411011", func(t *testing.T) {
// 		t.Parallel()

// 		var want int64 = 33480829
// 		assert.Equal(t, want, DemoCurve25.Order(), "wrong order")
// 	})

// }

// func TestOrderOf(t *testing.T) {
// 	t.Parallel()
// 	t.Run("curve_263_2_3", func(t *testing.T) {
// 		t.Parallel()
// 		var c = Curve{
// 			F: field.NewFinite(263),
// 			A: 2,
// 			B: 3,
// 		}
// 		// Test cardinality first
// 		var points = c.Points()
// 		assert.Equal(t, 270, len(points), "wrong number of points")

// 		// Pick a "good" point (i.e generator)
// 		var g = Point{X: 200, Y: 39}
// 		assert.True(t, c.Valid(g))
// 		var order = c.OrderOf(g)
// 		var orderBG = c.OrderBG(g)
// 		assert.Equal(t, int64(270), order, "wrong order")
// 		assert.Equal(t, order, orderBG, "wrong order")

// 		// Now use a "bad" genertor (order 9)
// 		g = Point{X: 60, Y: 48}
// 		order = c.OrderOf(g)
// 		orderBG = c.OrderBG(g)
// 		assert.True(t, c.Valid(g))
// 		assert.Equal(t, int64(9), order, "wrong order")
// 		assert.Equal(t, order, orderBG, "wrong order")

// 		// Enumerate all points and verify we get back to where
// 		// we start
// 		points = []Point{
// 			{X: 60, Y: 48},
// 			{X: 128, Y: 81},
// 			{X: 144, Y: 35},
// 			{X: 102, Y: 90},
// 			{X: 102, Y: 173},
// 			{X: 144, Y: 228},
// 			{X: 128, Y: 182},
// 			{X: 60, Y: 215},
// 			{Inf: true},
// 			{X: 60, Y: 48},
// 		}

// 		var acc = Point{Inf: true}
// 		for i, p := range points {
// 			var r = c.ScalarM(int64(i+1), g)
// 			acc = c.Add(acc, g)

// 			if r != acc {
// 				t.Errorf("%+v != %+v", r, acc)
// 			}

// 			if p != acc {
// 				t.Errorf("expected %+v, got %+v", p, acc)
// 			}

// 			// Assert that order * point is the identity
// 			// element
// 			r = c.ScalarM(order, p)
// 			assert.True(t, r.Inf)
// 		}
// 	})

// 	t.Run("curve_17_0_7", func(t *testing.T) {
// 		t.Parallel()

// 		var c = Curve{
// 			F: field.NewFinite(17),
// 			A: 0,
// 			B: 7,
// 		}
// 		// Test cardinality first
// 		var points = c.Points()
// 		assert.Equal(t, 18, len(points), "wrong number of points")

// 		var tests = []struct{
// 			g Point
// 			r int64
// 		}{
// 			{
// 				g: Point{X: 15, Y: 13},
// 				r: 18,
// 			},
// 			{
// 				g: Point{X: 3, Y: 0},
// 				r: 2,
// 			},
// 			{
// 				g: Point{X: 5, Y: 9},
// 				r: 3,
// 			},
// 		}
// 		for _, tc := range tests {
// 			assert.True(t, c.Valid(tc.g))
// 			assert.Equal(t, tc.r, c.OrderOf(tc.g))
// 			//			assert.Equal(t, tc.r, c.OrderBG(tc.g))
// 		}
// 	})

// 	t.Run("curve_33489583_-3_3411011", func(t *testing.T) {
// 		t.Parallel()
// 		var c = Curve{
// 			F: field.NewFinite(33489583),
// 			A: -3,
// 			B: 3411011,
// 		}

// 		// Pick a "good" point (i.e generator).
// 		var g = Point{X: 12272011, Y: 8490180}
// 		var order = c.OrderOf(g)
// 		var want int64 = 33480829
// 		assert.Equal(t, want, order, "wrong order")
// 		var orderBG = c.OrderBG(g)
// 		assert.Equal(t, want, orderBG, "wrong order (bg)")
// 	})
// 	//test that a bunch of points are equal to identity when multiplied by the order of the curve
// }

// func TestVerify(t *testing.T) {
// 	t.Parallel()
// 	assert.Nil(t, DemoCurve25.Verify())
// }

// func TestSetGenerator(t *testing.T) {
// 	var tests = []struct{
// 		c Curve
// 		bs int
// 	}{
// 		{
// 			c: *DemoCurve25,
// 			bs: 25,
// 		},
// 		{
// 			c: *DemoCurve33,
// 			bs: 33,
// 		},
// 	}

// 	for _, test := range tests {
// 		test.c.SetGenerator(test.c.G, 0)
// 		assert.Equal(t, test.bs, test.c.BS)
// 	}
// }
