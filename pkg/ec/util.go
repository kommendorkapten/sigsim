package ec

import (
	"fmt"
	"math/big"
)

// OrderOf calculates the order for the provided point.
// The order is the cardinality of the set of points that which can be
// reached by multiplying p with a scalar.
// This function runs in O(2^N) where N is the order of the subgroup.
func OrderOf(c *Curve, p Point) *big.Int {
	var order = big.NewInt(0)
	var cp Point
	var pp = p
	var one = big.NewInt(1)

	for {
		order.Add(order, one)

		cp = c.Add(pp, p)
		if cp.Equal(p) {
			// We reached our starting point
			return order
		}

		pp = cp
	}

	return big.NewInt(0)
}

// type job struct{
// 	start, stop int64
// 	ctx context.Context
// 	c chan jobRes
// 	pj []Point
// 	q Point
// 	p Point
// }

// type jobRes struct {
// 	mp, j int64
// }

// // OrderBG computes the order of a point on the curve using
// // Baby-step giant-step
// func (c *Curve) OrderBG(p Point) int64 {
// 	var f = math.Sqrt(float64(c.F.P()))
// 	var m = int64(math.Ceil(f)) + 1
// 	var pj = make([]Point, m)
// 	var q = c.ScalarM(c.F.P() + 1, p)
// 	var mp int64 = -1

// 	// get bounds from hasses theorem
// 	var qsqrt = int64(math.Ceil(math.Sqrt(float64(c.F.P()))))
// 	var hMin = c.F.P() + 1 - 2 * qsqrt
// 	var hMax = c.F.P() + 1 + 2 * qsqrt

// 	var wg sync.WaitGroup
// 	// Precompute pj = j * p for j in [0, m]
// 	var chunk = m / Parallel
// 	for i := int64(0); i < Parallel; i++ {
// 		var j = job{
// 			start: i * chunk,
// 			stop: (i + 1) * chunk,
// 		}
// 		if i == (Parallel - 1) {
// 			j.stop = m
// 		}
// 		wg.Add(1)
// 		go func(myj job){
// 			for j := myj.start; j < myj.stop; j++ {
// 				pj[j] = c.ScalarM(j, p)
// 			}

// 			wg.Done()
// 		}(j)
// 	}
// 	wg.Wait()

// 	// Found a point pj that satisfies
// 	// (q + k*2*m*p).X = pj.X
// 	chunk = (hMax - hMin) / Parallel
// 	var res = make(chan jobRes, 1)

// 	ctx, stop := context.WithCancel(context.Background())

// 	for i := int64(0); i < Parallel; i++ {
// 		var job = job{
// 			start: i * chunk,
// 			stop: (i + 1) * chunk,
// 			ctx: ctx,
// 			c: res,
// 			pj: pj,
// 			q: q,
// 			p: p,
// 		}

// 		if job.start == 0 {
// 			job.start++
// 		}

// 		// Let the last one do a bit of extra work
// 		if i == (Parallel - 1) {
// 			job.stop = hMax
// 		}
// 		go c.approxOrder(&job)
// 	}

// 	var jr = <- res
// 	// Got a value, stop all goroutines
// 	stop()

// 	// (mp +/- j)*p is now the identity element
// 	var id Point

// 	id = c.ScalarM(jr.mp + jr.j, p)
// 	if id.Inf {
// 		mp = jr.mp + jr.j
// 	} else {
// 		mp = jr.mp - jr.j
// 	}

// 	// mp may be a composite, find the minimal value satisfying
// 	// mp * p = identity element
// 	var pfs = smath.PrimeFactors(mp)
// 	for i := 0; i < len(pfs); {
// 		var s = mp / pfs[i]

// 		// Residual is smaller than current prime factor
// 		if s == 0 {
// 			break
// 		}

// 		id = c.ScalarM(s, p)
// 		if id.Inf {
// 			mp = s
// 		} else {
// 			i++
// 		}
// 	}
// 	// mp is now the order of point p

// 	return mp
// }

// func (c *Curve) approxOrder(job *job) {
// 	var cnt = 0
// 	var m = int64(len(job.pj))

// 	fmt.Printf("%d to %d\n", job.start, job.stop)

// 	for k := job.start; k < job.stop; k++ {
// 		var cand Point
// 		var k2m = k * 2 * m

// 		cand = c.Add(job.q, c.ScalarM(k2m, job.p))

// 		for j := int64(0); j < m; j++ {
// 			if cand.X == job.pj[j].X {
// 				var mp = c.F.P() + 1 + k2m
// 				// We found a valid point
// 				job.c <- jobRes{
// 					mp: mp,
// 					j: j,
// 				}
// 				return
// 			}
// 		}

// 		cnt++

// 		if (cnt % 100000) == 0 {
// 			if job.ctx.Err() != nil {
// 				// Context is cancelled
// 				return
// 			}
// 		}
// 	}
// }


// Verify verifies all the parameters of the curve.
// Never run this for a curve that has a order larger than ~2^40.
// This function runs in O(2^N).
func Verify(c *Curve) error {
	// Is the underlying field a prime
	if !c.F.P().ProbablyPrime(256) {
		return fmt.Errorf("field order %d is not prime", c.F.P())
	}

	if c.Discriminant().BitLen() == 0 {
		return fmt.Errorf("discriminant is non-zero")
	}

	// Is generator point on curve
	if !c.Valid(c.G) {
		return fmt.Errorf("generator point is not on curve")
	}

	// Verify order of the point
	var order = OrderOf(c, c.G)
	var eq = order.Cmp(c.N)
	if eq != 0 {
		return fmt.Errorf("invalid order for generator point %s, expected %s",
			order, c.N)
	}

	if !c.N.ProbablyPrime(256) {
		return fmt.Errorf("curve order %d is not prime", c.N)
	}

	// Verify the bitsize of the order
	if c.N.BitLen() != c.BS {
		return fmt.Errorf("bitlength %d for curver order does not match %d",
			c.N.BitLen(), c.BS)
	}

	return nil
}

// // Points calculates and returns all points on the curve.
// // This function can take long time to finish, use with caution.
// func (c *Curve) Points() []Point {
// 	var points = map[Point]struct{}{}
// 	var canSquareRoot = (c.F.P() % 4) == 3

// 	// Add the infinity point
// 	points[Point{Inf: true}] = struct{}{}

// 	var x, y int64
// 	for x = 0; x < c.F.P(); x++ {
// 		if canSquareRoot {
// 			var err error
// 			if y, err = c.Y(x); err == nil {
// 				var p = Point{X: x, Y: y}
// 				var valid = c.Valid(p)

// 				if valid {
// 					// both (x, y) and (x, -y) are valid
// 					points[p] = struct{}{}
// 					if p.Y > 0 {
// 						p.Y = -p.Y + c.F.P()
// 						points[p] = struct{}{}
// 					}
// 				}
// 			}

// 			continue
// 		}

// 		for y = 0; y < c.F.P(); y++ {
// 			var p = Point{X: x, Y: y}
// 			var valid = c.Valid(p)
// 			if valid {
// 				points[p] = struct{}{}
// 			}
// 		}
// 	}

// 	var res = make([]Point, 0, len(points))
// 	for p := range points {
// 		res = append(res, p)
// 	}

// 	return res
// }

// // CountPoints using baby-step giant-step
// // https://en.wikipedia.org/wiki/Counting_points_on_elliptic_curves
// func (c *Curve) Order() int64 {
// 	var f = math.Sqrt(float64(c.F.P()))
// 	var sq = int64(math.Ceil(f))
// 	var nMin = c.F.P() + 1 - 2 * sq
// 	var nMax = c.F.P() + 1 + 2 * sq

// 	for {
// 		var p = c.RandomPoint()
// 		fmt.Printf("%+v\n", p)
// 		var mp = c.OrderBG(p)
// 		var n []int64

// 		for c := nMin; c <= nMax; c++ {
// 			if (c % mp) == 0 {
// 				n = append(n, c)
// 			}
// 		}

// 		if len(n) == 1 {
// 			return n[0]
// 		}
// 	}
// }
