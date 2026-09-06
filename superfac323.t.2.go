package main

import (
	"bufio"
	"context"
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
)

var (
	ZERO        = big.NewInt(0)
	ONE         = big.NewInt(1)
	TWO         = big.NewInt(2)
	THREE       = big.NewInt(3)
	FOUR        = big.NewInt(4)
	FIVE        = big.NewInt(5)
	EIGHT       = big.NewInt(8)
	TEN         = big.NewInt(10)
	HUNDRED     = big.NewInt(100)
	THOUSAND    = big.NewInt(1000)
	TENTHOUSAND = big.NewInt(10000)
	BILLION     = big.NewInt(1000000000)

	n = big.NewInt(0)

	s     string
	olds1 int
	s1    int
)

type point struct {
	x *big.Int
	y *big.Int
}

func newPoint(x, y *big.Int) *point {
	return &point{
		x: new(big.Int).Set(x),
		y: new(big.Int).Set(y),
	}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	if scanner.Scan() {
		sInput := scanner.Text()
		if len(sInput) == 0 {
			return
		}

		if sInput[0] == 'f' || sInput[0] == 'F' {
			s = strings.TrimSpace(sInput[1:])
			s1 = 0
			olds1 = 0
			n = eval(s)
			fmt.Printf("[%s]\n", n.String())
		} else {
			n, _ = new(big.Int).SetString(sInput, 10)
		}

		starttime := time.Now()
		factorize(n)
		duration := time.Since(starttime).Seconds()

		fmt.Printf("duration: %d seconds\n\n", int64(duration))
	}
}

func eval(s string) *big.Int {
	oldn0 := big.NewInt(0)
	oldn1 := big.NewInt(0)
	oldn2 := big.NewInt(0)
	resN := big.NewInt(0)

	var oldop0, oldop1, oldop2, op byte

	for s1 < len(s) {
		switch s[s1] {
		case '(', '[', '{':
			s1++
			resN = eval(s)
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			resN = readNum(s)
		default:
		}

		if s1 < len(s) {
			switch s[s1] {
			case ')', ']', '}', '!', '#', 'r', 'R', '^', '*', '/', '%', '+', '-':
				op = s[s1]
				s1++
			default:
			}
		} else {
			op = 0
		}

		switch op {
		case 0, ')', ']', '}':
			resN = evalPower(oldn2, resN, oldop2)
			resN = evalProduct(oldn1, resN, oldop1)
			resN = evalSum(oldn0, resN, oldop0)
			return resN
		case '!', '#':
			resN = evalFact(resN, op)
		case 'r', 'R':
			resN = readNum(s)
			resN = evalRand(op, resN)
		case '^':
			resN = evalPower(oldn2, resN, oldop2)
			oldn2 = new(big.Int).Set(resN)
			oldop2 = op
		case '*', '/', '%':
			resN = evalPower(oldn2, resN, oldop2)
			oldop2 = 0
			resN = evalProduct(oldn1, resN, oldop1)
			oldn1 = new(big.Int).Set(resN)
			oldop1 = op
		case '+', '-':
			resN = evalPower(oldn2, resN, oldop2)
			oldop2 = 0
			resN = evalProduct(oldn1, resN, oldop1)
			oldop1 = 0
			resN = evalSum(oldn0, resN, oldop0)
			oldn0 = new(big.Int).Set(resN)
			oldop0 = op
		default:
		}
	}
	return resN
}

func readNum(s string) *big.Int {
	olds1 = s1
	for s1 < len(s) && unicode.IsDigit(rune(s[s1])) {
		s1++
	}
	resN, _ := new(big.Int).SetString(s[olds1:s1], 10)
	return resN
}

func evalRand(op byte, oldn *big.Int) *big.Int {
	resN := big.NewInt(1)
	switch op {
	case 'r', 'R':
		bitLen := oldn.Int64()
		if bitLen > 0 {
			r := rand.New(rand.NewSource(time.Now().UnixNano()))
			resN.Rand(r, new(big.Int).Lsh(ONE, uint(bitLen)))
		}
	default:
		resN = new(big.Int).Set(oldn)
	}
	return resN
}

func evalFact(oldn *big.Int, op byte) *big.Int {
	resN := big.NewInt(1)
	i := big.NewInt(1)
	j := big.NewInt(1)
	prime := true

	switch op {
	case '!':
		for i = big.NewInt(1); i.Cmp(oldn) <= 0; i.Add(i, ONE) {
			resN.Mul(resN, i)
		}
	case '#':
		for i = big.NewInt(1); i.Cmp(oldn) <= 0; i.Add(i, ONE) {
			prime = true
			sq := new(big.Int)
			rem := new(big.Int)
			for j = big.NewInt(2); prime && sq.Mul(j, j).Cmp(i) <= 0; j.Add(j, ONE) {
				if rem.Rem(i, j).Cmp(ZERO) == 0 {
					prime = false
				}
			}
			if prime {
				resN.Mul(resN, i)
			}
		}
	default:
		resN = new(big.Int).Set(oldn)
	}
	return resN
}

func evalPower(oldn, n1 *big.Int, op byte) *big.Int {
	resN := big.NewInt(0)
	switch op {
	case '^':
		resN.Exp(oldn, n1, nil)
	default:
		resN = new(big.Int).Set(n1)
	}
	return resN
}

func evalProduct(oldn, n1 *big.Int, op byte) *big.Int {
	resN := big.NewInt(0)
	switch op {
	case '*':
		resN.Mul(oldn, n1)
	case '/':
		resN.Quo(oldn, n1)
	case '%':
		resN.Rem(oldn, n1)
	default:
		resN = new(big.Int).Set(n1)
	}
	return resN
}

func evalSum(oldn, n1 *big.Int, op byte) *big.Int {
	resN := big.NewInt(0)
	switch op {
	case '+':
		resN.Add(oldn, n1)
	case '-':
		resN.Sub(oldn, n1)
	default:
		resN = new(big.Int).Set(n1)
	}
	return resN
}

func isprime(val *big.Int) bool {
	if val.BitLen() < 20 {
		return brutep(val)
	}
	return fermat(val)
}

func brutep(val *big.Int) bool {
	a := big.NewInt(2)
	fmt.Print("brutep:  ")
	sq := new(big.Int)
	rem := new(big.Int)

	for sq.Mul(a, a).Cmp(val) <= 0 {
		if rem.Rem(val, a).Cmp(ZERO) == 0 {
			return false
		}
		a.Add(a, ONE)
	}
	return true
}

func fermat(val *big.Int) bool {
	T := big.NewInt(1)
	a := big.NewInt(2)

	fmt.Print("fermat:  ")

	if val.Cmp(TWO) < 0 {
		return false
	}
	if new(big.Int).Rem(val, TWO).Cmp(ZERO) == 0 {
		return false
	}

	T.Set(val)

	for a.Cmp(HUNDRED) < 0 && T.Cmp(val) == 0 {
		pow := new(big.Int).Exp(a, val, val)
		diff := new(big.Int).Sub(pow, a)
		T.GCD(nil, nil, val, diff)
		a.Add(a, ONE)
	}

	return T.Cmp(val) >= 0
}

func factorize(val *big.Int) bool {
	factor := big.NewInt(1)
	prime := false

	if isprime(val) {
		fmt.Println(val)
		return true
	}

	fmt.Print("\rwanless...          ")
	factor = factorizewanless(val, THREE)

	if factor.Cmp(ONE) > 0 && factor.Cmp(val) < 0 {
		fmt.Println()
		factorize(factor)
		factorize(new(big.Int).Quo(val, factor))
		return prime
	}

	fmt.Print("\rbrute...          ")
	factor = factorizebrute(val)

	if factor.Cmp(ONE) > 0 && factor.Cmp(val) < 0 {
		fmt.Println()
		factorize(factor)
		factorize(new(big.Int).Quo(val, factor))
		return prime
	}

	factor = factorizempqs(val)

	if factor.Cmp(ONE) > 0 && factor.Cmp(val) < 0 {
		fmt.Println()
		factorize(factor)
		factorize(new(big.Int).Quo(val, factor))
		return prime
	}

	factor = factorizeecm(val)

	if factor.Cmp(ONE) > 0 && factor.Cmp(val) < 0 {
		fmt.Println()
		factorize(factor)
		factorize(new(big.Int).Quo(val, factor))
		return prime
	}

	fmt.Print("\rwanless...          ")
	factor = factorizewanless(val, TENTHOUSAND)

	if factor.Cmp(ONE) > 0 && factor.Cmp(val) < 0 {
		fmt.Println()
		factorize(factor)
		factorize(new(big.Int).Quo(val, factor))
		return prime
	}

	factor = factorizewe(val)

	if factor.Cmp(ONE) > 0 && factor.Cmp(val) < 0 {
		fmt.Println()
		factorize(factor)
		factorize(new(big.Int).Quo(val, factor))
		return prime
	}

	fmt.Printf("composite\t%s\n", val.String())
	return false
}

func factorizewanless(val, extent *big.Int) *big.Int {
	T := big.NewInt(1)
	a := big.NewInt(2)

	if val.Cmp(TWO) < 0 {
		return ONE
	}
	if new(big.Int).Rem(val, TWO).Cmp(ZERO) == 0 {
		return TWO
	}

	sq := new(big.Int)
	for sq.Mul(a, a).Cmp(val) <= 0 && (T.Cmp(ONE) == 0 || T.Cmp(val) == 0) && a.Cmp(extent) < 0 {
		pow := new(big.Int).Exp(a, val, val)
		diff := new(big.Int).Sub(pow, a)
		T.GCD(nil, nil, val, diff)
		a.Add(a, TWO)
	}

	return T
}

func factorizebrute(val *big.Int) *big.Int {
	a := big.NewInt(2)
	sq := new(big.Int)
	rem := new(big.Int)

	for a.Cmp(TENTHOUSAND) < 0 && sq.Mul(a, a).Cmp(val) <= 0 {
		if rem.Rem(val, a).Cmp(ZERO) == 0 {
			return a
		}
		a.Add(a, ONE)
	}

	return val
}

// Parallelized factorizewe using goroutines and context cancellation
func factorizewe(val *big.Int) *big.Int {
	if val.Cmp(TWO) < 0 {
		return ONE
	}
	if new(big.Int).Rem(val, TWO).Cmp(ZERO) == 0 {
		return TWO
	}

	wanless := big.NewInt(2)
	nbits := big.NewInt(1)

	for wanless.Cmp(val) < 0 {
		wanless.Mul(wanless, TWO)
		nbits.Add(nbits, ONE)
	}

	numWorkers := runtime.NumCPU()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	resultChan := make(chan *big.Int, 1)

	// Thread-safe atomic counter for base testing allocation
	var baseCounter uint64 = 0
	var wg sync.WaitGroup

	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			T := big.NewInt(1)
			prodA := big.NewInt(1)
			b := big.NewInt(1)
			pow := big.NewInt(0)
			diff := big.NewInt(0)

			for {
				select {
				case <-ctx.Done():
					return
				default:
				}

				baseIdx := atomic.AddUint64(&baseCounter, 1)

				aStart := new(big.Int).SetUint64(baseIdx - 1)
				aStart.Mul(aStart, nbits)
				aStart.Add(aStart, TWO)

				prodA.Set(ONE)
				aCur := new(big.Int).Set(aStart)

				for i := big.NewInt(1); i.Cmp(nbits) <= 0; i.Add(i, ONE) {
					prodA.Mul(prodA, aCur)
					prodA = modpos(prodA, val)
					aCur.Add(aCur, ONE)
				}

				b.Exp(prodA, wanless, val)
				pow.Exp(b, val, val)
				diff.Sub(pow, b)
				T.GCD(nil, nil, val, diff)

				if T.Cmp(ONE) > 0 && T.Cmp(val) < 0 {
					select {
					case resultChan <- new(big.Int).Set(T):
						cancel()
					default:
					}
					return
				}
			}
		}(w)
	}

	go func() {
		wg.Wait()
		close(resultChan)
	}()

	if res, ok := <-resultChan; ok {
		return res
	}

	return val
}

func rand2(r *rand.Rand) *big.Int {
	res := new(big.Int)
	res.Rand(r, new(big.Int).Lsh(ONE, 50))
	return res
}

func gcd(a, b *big.Int) *big.Int {
	return new(big.Int).GCD(nil, nil, a, b)
}

func nextp(val *big.Int) *big.Int {
	p := new(big.Int).Set(val)
	for {
		p.Add(p, ONE)
		if p.ProbablyPrime(10) {
			break
		}
	}
	return p
}

func inverse(a, b *big.Int) *big.Int {
	return new(big.Int).ModInverse(a, b)
}

func modpos(a, b *big.Int) *big.Int {
	res := new(big.Int).Mod(a, b)
	if res.Cmp(ZERO) < 0 {
		res.Add(res, b)
	}
	return res
}

func addition_1(val *big.Int, P1, P2, P3 *point) int {
	delta_x := modpos(new(big.Int).Sub(P2.x, P1.x), val)
	delta_y := modpos(new(big.Int).Sub(P2.y, P1.y), val)

	sumY := new(big.Int).Add(P1.y, P2.y)
	doubleVal := new(big.Int).Mul(val, TWO)

	if P1.x.Cmp(P2.x) == 0 &&
		(sumY.Cmp(ZERO) == 0 || sumY.Cmp(val) == 0 || sumY.Cmp(doubleVal) == 0) {
		P3.x.Set(ZERO)
		P3.y.Set(ONE)
		return 1
	}

	inv := inverse(delta_x, val)
	if inv == nil {
		return 0
	}
	m := modpos(new(big.Int).Mul(delta_y, inv), val)

	m2 := new(big.Int).Mul(m, m)
	sumX := new(big.Int).Add(P1.x, P2.x)
	P3.x = modpos(new(big.Int).Sub(m2, sumX), val)

	diffX := new(big.Int).Sub(P1.x, P3.x)
	P3.y = modpos(new(big.Int).Sub(new(big.Int).Mul(m, diffX), P1.y), val)

	return 0
}

func addition_2(a, val *big.Int, P1, P3 *point) {
	num := new(big.Int).Add(new(big.Int).Mul(THREE, new(big.Int).Mul(P1.x, P1.x)), a)
	den := new(big.Int).Mul(TWO, P1.y)

	inv := inverse(den, val)
	if inv == nil {
		return
	}

	m := modpos(new(big.Int).Mul(num, inv), val)

	m2 := new(big.Int).Mul(m, m)
	doubleX := new(big.Int).Mul(TWO, P1.x)
	P3.x = modpos(new(big.Int).Sub(m2, doubleX), val)

	diffX := new(big.Int).Sub(P1.x, P3.x)
	P3.y = modpos(new(big.Int).Sub(new(big.Int).Mul(m, diffX), P1.y), val)
}

// Thread-safe multiply with d passed as a pointer parameter
func multiply(a, q1, val *big.Int, P, R *point, d *big.Int) int {
	value := 1
	k := new(big.Int)
	A := newPoint(ZERO, ZERO)
	B := newPoint(ZERO, ZERO)
	C := newPoint(ZERO, ZERO)

	A.x.Set(P.x)
	A.y.Set(P.y)

	B.x.Set(ZERO)
	B.y.Set(ONE)

	k.Set(q1)

	for value != 0 && k.Cmp(ZERO) > 0 {
		if new(big.Int).Rem(k, TWO).Cmp(ZERO) != 0 {
			d.Set(gcd(modpos(new(big.Int).Sub(B.x, A.x), val), val))

			k.Sub(k, ONE)
			if d.Cmp(ONE) == 0 || d.Cmp(val) == 0 {
				value = 1
			} else {
				value = 0
			}

			if A.x.Cmp(ZERO) == 0 && A.y.Cmp(ONE) == 0 {
			} else if B.x.Cmp(ZERO) == 0 && B.y.Cmp(ONE) == 0 {
				B.x.Set(A.x)
				B.y.Set(A.y)
			} else if value == 1 {
				addition_1(val, A, B, C)
				B.x.Set(C.x)
				B.y.Set(C.y)
			}
		} else {
			d.Set(gcd(modpos(new(big.Int).Mul(TWO, A.y), val), val))

			k.Rsh(k, 1)
			if d.Cmp(ONE) == 0 || d.Cmp(val) == 0 {
				value = 1
			} else {
				value = 0
			}

			if value == 1 {
				addition_2(a, val, A, C)
				A.x.Set(C.x)
				A.y.Set(C.y)
			}
		}
	}

	R.x.Set(B.x)
	R.y.Set(B.y)
	R.x = modpos(R.x, val)
	R.y = modpos(R.y, val)

	if R.x.Cmp(ZERO) == 0 && R.y.Cmp(ONE) == 0 {
		return -1
	}
	if value == 1 {
		return 0
	}
	return 1
}

// Parallel FactorizeECM using goroutines across workers
func factorizeecm(val *big.Int) *big.Int {
	if new(big.Int).Rem(val, TWO).Cmp(ZERO) == 0 {
		return TWO
	}
	if new(big.Int).Rem(val, THREE).Cmp(ZERO) == 0 {
		return THREE
	}
	if val.Cmp(ONE) == 0 {
		return ONE
	}

	numWorkers := runtime.NumCPU()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	resultChan := make(chan *big.Int, 1)
	var activeB atomic.Value
	activeB.Store(THOUSAND.String())

	var wg sync.WaitGroup

	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			r := rand.New(rand.NewSource(time.Now().UnixNano() + int64(workerID)*1000000))

			B := big.NewInt(0)
			B.Set(THOUSAND)

			for {
				select {
				case <-ctx.Done():
					return
				default:
				}

				activeB.Store(B.String())

				for curve := int64(1); curve <= 50; curve++ {
					select {
					case <-ctx.Done():
						return
					default:
					}

					a := rand2(r)
					X := newPoint(ZERO, ONE)
					Y := newPoint(ZERO, ZERO)
					dLocal := new(big.Int)

					found := 0
					newq := big.NewInt(2)

					for newq.Cmp(B) < 0 && found != 1 {
						q := new(big.Int).Set(newq)
						q1 := new(big.Int).Set(q)
						l := new(big.Int).Quo(B, q)

						for q1.Cmp(l) <= 0 {
							q1.Mul(q1, q)
						}

						found = multiply(a, q1, val, X, Y, dLocal)
						X.x.Set(Y.x)
						X.y.Set(Y.y)

						newq = nextp(q)
					}

					g := gcd(dLocal, val)

					if g.Cmp(ONE) > 0 && g.Cmp(val) < 0 {
						select {
						case resultChan <- g:
							cancel()
						default:
						}
						return
					}
				}

				B.Mul(B, TEN)
				if B.Cmp(BILLION) > 0 {
					break
				}
			}
		}(w)
	}

	go func() {
		wg.Wait()
		close(resultChan)
	}()

	if res, ok := <-resultChan; ok {
		return res
	}

	return val
}

func sqrt(in *big.Int) *big.Int {
	factor1 := big.NewInt(1)
	factor2 := new(big.Int).Set(in)
	swapfactor := big.NewInt(0)

	for {
		factor1.Quo(new(big.Int).Add(factor1, factor2), TWO)
		factor2.Quo(in, factor1)

		if factor1.Cmp(factor2) > 0 {
			swapfactor.Set(factor1)
			factor1.Set(factor2)
			factor2.Set(swapfactor)
		}

		if new(big.Int).Sub(factor2, factor1).Cmp(ONE) <= 0 {
			break
		}
	}

	return factor1
}

func legendre(n, p *big.Int) int {
	a := new(big.Int).Rem(n, p)
	m := new(big.Int).Set(p)
	t := 1

	for a.Cmp(ZERO) != 0 {
		k := new(big.Int).Rem(m, EIGHT)
		zyva := k.Cmp(THREE) == 0 || k.Cmp(FIVE) == 0

		for new(big.Int).Rem(a, TWO).Cmp(ZERO) == 0 {
			a.Quo(a, TWO)
			if zyva {
				t = -t
			}
		}
		swap := new(big.Int).Set(a)
		a.Set(m)
		m.Set(swap)

		x := new(big.Int).Rem(a, FOUR)
		y := new(big.Int).Rem(m, FOUR)

		if x.Cmp(THREE) == 0 && x.Cmp(y) == 0 {
			t = -t
		}
		a.Rem(a, m)
	}

	if m.Cmp(ONE) == 0 {
		return t
	}
	return 0
}

func sqrtMod(n, p *big.Int) *big.Int {
	a := new(big.Int).Rem(n, p)
	if new(big.Int).Rem(p, FOUR).Cmp(THREE) == 0 {
		exp := new(big.Int).Rsh(new(big.Int).Add(p, ONE), 2)
		return new(big.Int).Exp(a, exp, p)
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	var d int
	for {
		d = 2 + int(math.Round(r.Float64()*1000))
		if legendre(big.NewInt(int64(d)), p) != 1 {
			break
		}
	}

	s := 0
	t := new(big.Int).Sub(p, ONE)
	for new(big.Int).Rem(t, TWO).Cmp(ZERO) == 0 {
		s++
		t.Rsh(t, 1)
	}

	A := new(big.Int).Exp(a, t, p)
	D := new(big.Int).Exp(big.NewInt(int64(d)), t, p)
	m := 0
	ADpowM := new(big.Int).Set(A)
	twoPowI := 1
	D2 := new(big.Int).Set(D)

	for exp := 1 << uint(s-1); exp != 0; exp >>= 1 {
		if new(big.Int).Exp(ADpowM, big.NewInt(int64(exp)), p).Cmp(new(big.Int).Sub(p, ONE)) == 0 {
			m += twoPowI
			ADpowM.Rem(new(big.Int).Mul(ADpowM, D2), p)
		}
		twoPowI <<= 1
		D2.Rem(new(big.Int).Mul(D2, D2), p)
	}

	exp1 := new(big.Int).Rsh(new(big.Int).Add(t, ONE), 1)
	term1 := new(big.Int).Exp(a, exp1, p)
	term2 := new(big.Int).Exp(D, big.NewInt(int64(m>>1)), p)

	return new(big.Int).Rem(new(big.Int).Mul(term1, term2), p)
}

func log2(n int) byte {
	k := n
	var log byte = 1
	for k != 1 {
		k >>= 1
		log++
	}
	return log
}

func prima(i int) bool {
	if i == 2 || i == 3 || i == 5 {
		return true
	}
	rac := int(math.Sqrt(float64(i))) + 1
	var k int
	for k = 2; k != rac; k++ {
		if i%k == 0 {
			break
		}
	}
	return k == rac
}

func Pow(x, k int) *big.Int {
	if k == 0 {
		return ONE
	}
	r := Pow(x, k/2)
	r = new(big.Int).Mul(r, r)
	if k%2 == 0 {
		return r
	}
	return new(big.Int).Mul(r, big.NewInt(int64(x)))
}

type relation struct {
	facto     *big.Int
	q         *big.Int
	exponents []byte
	bitmask   *big.Int
}

// Parallel MPQS factoring with dynamic worker routines
func factorizempqs(val *big.Int) *big.Int {
	const (
		taille     = 300000
		sup        = 30
		min        = 10
		tailleM1   = taille - 1
		multiplier = 1
	)

	ln2 := math.Log(2)
	un := ONE
	zero := ZERO

	if val.BitLen() < 100 || val.BitLen() > 250 {
		return val
	}

	val = new(big.Int).Mul(val, big.NewInt(int64(multiplier)))

	valFloat, _ := new(big.Float).SetInt(val).Float64()
	lnN := math.Log(valFloat)
	temp := 4 * math.Exp(math.Sqrt(lnN*math.Log(lnN)/12))
	base := int(temp * math.Log(temp))

	qInit := sqrt(new(big.Int).Quo(sqrt(new(big.Int).Mul(TWO, val)), big.NewInt(int64(taille))))
	racine := new(big.Int).Add(sqrt(val), un)

	tailprem := 1
	for i := 2; i <= base; i++ {
		if prima(i) && legendre(val, big.NewInt(int64(i))) == 1 {
			tailprem++
		}
	}

	prem := make([]int, tailprem+1)
	tailprem = 1
	prem[0] = -1
	for i := 2; i <= base; i++ {
		if prima(i) && legendre(val, big.NewInt(int64(i))) == 1 {
			prem[tailprem] = i
			tailprem++
		}
	}

	li := tailprem + sup
	col := tailprem

	tsqrt := make([]*big.Int, col)
	log2Arr := make([]byte, col)

	for i := min; i != tailprem; i++ {
		premi := prem[i]
		tsqrt[i] = sqrtMod(val, big.NewInt(int64(premi)))
		log2Arr[i] = byte(math.Ceil(math.Log(float64(premi)) / ln2))
	}

	relChan := make(chan relation, li)
	qChan := make(chan *big.Int, runtime.NumCPU()*2)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Polynomial Generator Worker
	go func() {
		qCurr := new(big.Int).Set(qInit)
		for {
			qCurr = nextp(qCurr)
			for legendre(val, qCurr) != 1 {
				qCurr = nextp(qCurr)
			}
			select {
			case qChan <- new(big.Int).Set(qCurr):
			case <-ctx.Done():
				return
			}
		}
	}()

	var relCount int32
	numWorkers := runtime.NumCPU()
	var wg sync.WaitGroup

	// Sieving Workers
	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			wArr := make([]byte, taille)
			zeros := make([]byte, taille)

			for {
				var qVal *big.Int
				select {
				case <-ctx.Done():
					return
				case qVal = <-qChan:
				}

				if atomic.LoadInt32(&relCount) >= int32(li) {
					return
				}

				a := new(big.Int).Exp(qVal, TWO, nil)
				b0 := sqrtMod(val, qVal)
				h := new(big.Int).Quo(new(big.Int).Sub(val, new(big.Int).Exp(b0, TWO, nil)), qVal)
				b1 := new(big.Int).Mod(new(big.Int).Mul(h, new(big.Int).ModInverse(new(big.Int).Mul(TWO, b0), qVal)), qVal)
				b := new(big.Int).Rem(new(big.Int).Add(b0, new(big.Int).Mul(b1, qVal)), a)

				if new(big.Int).Rem(b, TWO).Cmp(ZERO) == 0 {
					b = new(big.Int).Sub(a, b)
				}

				borne := byte(new(big.Int).Mul(racine, big.NewInt(int64(taille))).BitLen()) - log2(base)
				copy(wArr, zeros)

				for k := min; k != tailprem-1; k++ {
					premi := prem[k]
					ajout := log2Arr[k]
					ainv := new(big.Int).ModInverse(a, big.NewInt(int64(premi)))

					j := int(new(big.Int).Mod(new(big.Int).Mul(ainv, new(big.Int).Sub(tsqrt[k], b)), big.NewInt(int64(premi))).Int64())
					j2 := int(new(big.Int).Mod(new(big.Int).Mul(ainv, new(big.Int).Sub(new(big.Int).Neg(tsqrt[k]), b)), big.NewInt(int64(premi))).Int64())

					if j < j2 {
						j, j2 = j2, j
					}

					j2 = j - j2
					for j < taille {
						wArr[j] += ajout
						wArr[j-j2] += ajout
						j += premi
					}
				}

				for i := 0; i < taille; i++ {
					for ; wArr[i] < borne; i++ {
						if i == tailleM1 {
							break
						}
					}
					if i == taille {
						break
					}
					if wArr[i] >= borne {
						facto := new(big.Int).Add(new(big.Int).Mul(a, big.NewInt(int64(i))), b)
						ent := new(big.Int).Quo(new(big.Int).Sub(new(big.Int).Exp(facto, TWO, nil), val), a)

						bitmask := new(big.Int)
						exponents := make([]byte, col)

						if ent.Cmp(zero) < 0 {
							ent = new(big.Int).Neg(ent)
							exponents[0] = 1
							bitmask.SetBit(bitmask, 0, 1)
						}

						jIdx := 1
						var expo byte = 0
						premj := TWO
						smooth := false

						for {
							if new(big.Int).Rem(ent, premj).Cmp(zero) == 0 {
								ent.Quo(ent, premj)
								expo++
								if ent.Cmp(un) == 0 {
									exponents[jIdx] = expo
									if (expo & 1) == 1 {
										bitmask.SetBit(bitmask, jIdx, 1)
									}
									smooth = true
									break
								}
							} else {
								exponents[jIdx] = expo
								if (expo & 1) == 1 {
									bitmask.SetBit(bitmask, jIdx, 1)
								}
								expo = 0
								jIdx++
								if jIdx == tailprem {
									break
								}
								premj = big.NewInt(int64(prem[jIdx]))
							}
						}

						if smooth {
							if atomic.AddInt32(&relCount, 1) <= int32(li) {
								select {
								case relChan <- relation{facto: facto, q: qVal, exponents: exponents, bitmask: bitmask}:
								case <-ctx.Done():
									return
								}
							} else {
								return
							}
						}
					}
				}
			}
		}()
	}

	tab := make([]*big.Int, li)
	tabQ := make([]*big.Int, li)
	matrexp := make([][]byte, li)
	matr := make([]*big.Int, li)

	for i := 0; i < li; i++ {
		rel := <-relChan
		tab[i] = rel.facto
		tabQ[i] = rel.q
		matrexp[i] = rel.exponents
		matr[i] = rel.bitmask
	}

	cancel()
	wg.Wait()

	// Gaussian Elimination Phase
	liM1 := li - 1
	T := make([]*big.Int, li)
	bonPiv := new(big.Int)
	for i := 0; i < li; i++ {
		T[i] = new(big.Int)
		bonPiv.SetBit(bonPiv, i, 1)
		T[i].SetBit(T[i], i, 1)
	}

	var piv int
	for m := 0; m < col; m++ {
		piv = 0
		for {
			for piv < li && matr[piv].Bit(m) == 0 {
				piv++
			}
			if piv >= li {
				piv = -1
				break
			}
			if bonPiv.Bit(piv) == 1 {
				break
			}
			piv++
		}

		if piv == -1 {
			continue
		}
		bonPiv.SetBit(bonPiv, piv, 0)
		j2 := -1

		for {
			if j2 == liM1 {
				break
			}
			j2++
			for j2 < li && matr[j2].Bit(m) == 0 {
				j2++
			}
			if j2 >= li {
				break
			}
			if j2 != piv {
				matr[j2].Xor(matr[j2], matr[piv])
				T[j2].Xor(T[j2], T[piv])
			}
		}
	}

	// Extract Non-Trivial Factors
	ligneExp := make([]int, col)
	out := big.NewInt(1)

	for i := col; i < li; i++ {
		prodQ := new(big.Int).Set(un)
		ent := ONE
		inter := ONE

		for l := 0; l < col; l++ {
			ligneExp[l] = 0
		}

		for l := 0; l < li; l++ {
			if T[i].Bit(l) == 1 {
				ent = new(big.Int).Mod(new(big.Int).Mul(ent, tab[l]), val)
				for m := 0; m < col; m++ {
					ligneExp[m] += int(matrexp[l][m])
				}
				prodQ = new(big.Int).Rem(new(big.Int).Mul(prodQ, tabQ[l]), val)
			}
		}

		for l := 0; l < col; l++ {
			powVal := Pow(prem[l], ligneExp[l]/2)
			inter = new(big.Int).Rem(new(big.Int).Mul(inter, powVal), val)
		}

		diff := new(big.Int).Sub(ent, new(big.Int).Mul(inter, prodQ))
		fact := gcd(diff, val)

		if fact.Cmp(un) != 0 && fact.Cmp(val) != 0 {
			if fact.Cmp(big.NewInt(int64(multiplier))) == 0 {
				continue
			}
			if new(big.Int).Quo(val, fact).Cmp(big.NewInt(int64(multiplier))) == 0 {
				continue
			}
			if new(big.Int).Rem(fact, big.NewInt(int64(multiplier))).Cmp(zero) == 0 {
				out = new(big.Int).Quo(fact, big.NewInt(int64(multiplier)))
			} else {
				out = fact
			}
			break
		}
	}

	return out
}

