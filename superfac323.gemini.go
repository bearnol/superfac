package main

import (
	"bufio"
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"os"
//	"strconv"
	"strings"
	"time"
	"unicode"
)

var (
	ZERO        = big.NewInt(0)
	ONE         = big.NewInt(1)
	TWO         = big.NewInt(2)
	THREE       = big.NewInt(3)
	FOUR		 = big.NewInt(4)
	FIVE		 = big.NewInt(5)
	EIGHT		 = big.NewInt(8)
	TEN         = big.NewInt(10)
	HUNDRED     = big.NewInt(100)
	THOUSAND    = big.NewInt(1000)
	TENTHOUSAND = big.NewInt(10000)
	BILLION     = big.NewInt(1000000000)

	n = big.NewInt(0)
	d = big.NewInt(0)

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

func factorizewe(val *big.Int) *big.Int {
	T := big.NewInt(1)
	a := big.NewInt(2)
	b := big.NewInt(1)
	i := big.NewInt(1)
	wanless := big.NewInt(2)

	nbits := big.NewInt(1)
	prodA := big.NewInt(1)
	basestested := big.NewInt(0)

	if val.Cmp(TWO) < 0 {
		return ONE
	}
	if new(big.Int).Rem(val, TWO).Cmp(ZERO) == 0 {
		return TWO
	}

	for wanless.Cmp(val) < 0 {
		wanless.Mul(wanless, TWO)
		nbits.Add(nbits, ONE)
	}

	for T.Cmp(ONE) == 0 || T.Cmp(val) == 0 {
		basestested.Add(basestested, ONE)
		for i = big.NewInt(1); i.Cmp(nbits) <= 0; i.Add(i, ONE) {
			prodA.Mul(prodA, a)
			prodA = modpos(prodA, val)
			a.Add(a, ONE)
		}

		fmt.Printf("\rwanless ext...   base#%s", basestested.String())

		b.Exp(prodA, wanless, val)
		pow := new(big.Int).Exp(b, val, val)
		diff := new(big.Int).Sub(pow, b)
		T.GCD(nil, nil, val, diff)
	}

	fmt.Printf("\t[prodA=%s]", prodA.String())

	return T
}

func rand2() *big.Int {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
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

func multiply(a, q1, val *big.Int, P, R *point) int {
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
			d = gcd(modpos(new(big.Int).Sub(B.x, A.x), val), val)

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
			d = gcd(modpos(new(big.Int).Mul(TWO, A.y), val), val)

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

func factorizeecm(val *big.Int) *big.Int {
	found := 0
	var curve int64

	B := big.NewInt(0)
	l := big.NewInt(0)
	q := big.NewInt(0)
	q1 := big.NewInt(0)
	newq := big.NewInt(0)

	a := big.NewInt(0)
	g := big.NewInt(0)

	X := newPoint(ZERO, ZERO)
	Y := newPoint(ZERO, ZERO)

	if new(big.Int).Rem(val, TWO).Cmp(ZERO) == 0 {
		return TWO
	}
	if new(big.Int).Rem(val, THREE).Cmp(ZERO) == 0 {
		return THREE
	}
	if val.Cmp(ONE) == 0 {
		return ONE
	}

	B.Set(THOUSAND)

	for {
		for {
			a = rand2()
			X.x.Set(ZERO)
			X.y.Set(ONE)

			curve++
			fmt.Printf("\recm...   B=%s, curve#%d, a=%s          ", B.String(), curve, a.String())

			newq.Set(TWO)
			for newq.Cmp(B) < 0 && found != 1 {
				q.Set(newq)
				q1.Set(q)
				l.Quo(B, q)

				for q1.Cmp(l) <= 0 {
					q1.Mul(q1, q)
				}

				found = multiply(a, q1, val, X, Y)

				X.x.Set(Y.x)
				X.y.Set(Y.y)

				newq = nextp(q)
			}

			g = gcd(d, val)

			if !(curve < 50 && (g.Cmp(ONE) == 0 || g.Cmp(val) == 0)) {
				break
			}
		}

		B.Mul(B, TEN)
		curve = 0

		if !(B.Cmp(BILLION) <= 0 && (g.Cmp(ONE) == 0 || g.Cmp(val) == 0)) {
			break
		}
	}

	return g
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

func multMod(x, y, m int) int {
	w := int64(x) * int64(y)
	return int(w % int64(m))
}

func powMod(x, k, m int) int {
	if k == 0 {
		return 1
	}
	r := powMod(x, k/2, m)
	r = multMod(r, r, m)
	if k%2 == 0 {
		return r
	}
	return multMod(x, r, m)
}

func sqrtMod(n, p *big.Int) *big.Int {
	a := new(big.Int).Rem(n, p)
	if new(big.Int).Rem(p, FOUR).Cmp(THREE) == 0 {
		exp := new(big.Int).Rsh(new(big.Int).Add(p, ONE), 2)
		return new(big.Int).Exp(a, exp, p)
	}

	var d int
	for {
		d = 2 + int(math.Round(rand.Float64()*1000))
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
/*
type BigIntExtension struct {
	*big.Int
}

func BigI(i int) BigIntExtension {
	return BigIntExtension{big.NewInt(int64(i))}
}

func (b BigIntExtension) Equals(other BigIntExtension) bool {
	return b.Cmp(other.Int) == 0
}
*/
func f(i int64, racine, val *big.Int) *big.Int {
	k := new(big.Int).Add(racine, big.NewInt(i))
	return new(big.Int).Sub(new(big.Int).Mul(k, k), val)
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

	tailprem := 1
	var j, j2, k, premi, tmp int
	nblisse := -1
	nb := 0
	nbfaux := 0

	var inter, ent, racine, fact, premj, a, q, b, facto, ainv, b0, b1, h *big.Int

	out := big.NewInt(1)
	if val.BitLen() < 100 || val.BitLen() > 250 {
		return val
	}

	val = new(big.Int).Mul(val, big.NewInt(int64(multiplier)))

	valFloat, _ := new(big.Float).SetInt(val).Float64()
	lnN := math.Log(valFloat)
	temp := 4 * math.Exp(math.Sqrt(lnN*math.Log(lnN)/12))
	base := int(temp * math.Log(temp))

	var expo, ajout, borne byte

	q = sqrt(new(big.Int).Quo(sqrt(new(big.Int).Mul(TWO, val)), big.NewInt(int64(taille))))
	racine = new(big.Int).Add(sqrt(val), un)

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
	liM1 := li - 1

	tab := make([]*big.Int, li)
	tabQ := make([]*big.Int, li)
	matrexp := make([][]byte, li)
	for i := range matrexp {
		matrexp[i] = make([]byte, col)
	}

	matr := make([]*big.Int, li)
	for i := range matr {
		matr[i] = new(big.Int)
	}

	tsqrt := make([]*big.Int, col)
	log2Arr := make([]byte, col)
	w := make([]byte, taille)
	zeros := make([]byte, taille)

	for i := min; i != tailprem; i++ {
		premi = prem[i]
		tsqrt[i] = sqrtMod(val, big.NewInt(int64(premi)))
		log2Arr[i] = byte(math.Ceil(math.Log(float64(premi)) / ln2))
	}

	for nblisse < li {
		nb++
		q = nextp(q)
		for legendre(val, q) != 1 {
			q = nextp(q)
		}

		a = new(big.Int).Exp(q, TWO, nil)
		b0 = sqrtMod(val, q)
		h = new(big.Int).Quo(new(big.Int).Sub(val, new(big.Int).Exp(b0, TWO, nil)), q)
		b1 = new(big.Int).Mod(new(big.Int).Mul(h, new(big.Int).ModInverse(new(big.Int).Mul(TWO, b0), q)), q)
		b = new(big.Int).Rem(new(big.Int).Add(b0, new(big.Int).Mul(b1, q)), a)

		if new(big.Int).Rem(b, TWO).Cmp(ZERO) == 0 {
			b = new(big.Int).Sub(a, b)
		}

		borne = byte(new(big.Int).Mul(racine, big.NewInt(int64(taille))).BitLen()) - log2(base)
		copy(w, zeros)

		for k = min; k != tailprem-1; k++ {
			premi = prem[k]
			ajout = log2Arr[k]
			ainv = new(big.Int).ModInverse(a, big.NewInt(int64(premi)))

			j = int(new(big.Int).Mod(new(big.Int).Mul(ainv, new(big.Int).Sub(tsqrt[k], b)), big.NewInt(int64(premi))).Int64())
			j2 = int(new(big.Int).Mod(new(big.Int).Mul(ainv, new(big.Int).Sub(new(big.Int).Neg(tsqrt[k]),b)),big.NewInt(int64(premi))).Int64())

			if j < j2 {
				tmp = j2
				j2 = j
				j = tmp
			}

			j2 = j - j2
			for j < taille {
				w[j] += ajout
				w[j-j2] += ajout
				j += premi
			}
		}

		for i := 0; i < taille; i++ {
			for ; w[i] < borne; i++ {
				if i == tailleM1 {
					break
				}
			}
			if i == taille {
				break
			}
			if w[i] >= borne {
				nblisse++
				facto = new(big.Int).Add(new(big.Int).Mul(a, big.NewInt(int64(i))), b)
				ent = new(big.Int).Quo(new(big.Int).Sub(new(big.Int).Exp(facto, TWO, nil), val), a)

				matr[nblisse].SetInt64(0)

				if ent.Cmp(zero) < 0 {
					ent = new(big.Int).Neg(ent)
					matrexp[nblisse][0] = 1
					matr[nblisse].SetBit(matr[nblisse], 0, 1)
				} else {
					matrexp[nblisse][0] = 0
				}

				tab[nblisse] = facto
				tabQ[nblisse] = q
				j = 1
				expo = 0
				premj = TWO

				for {
					if new(big.Int).Rem(ent, premj).Cmp(zero) == 0 {
						ent.Quo(ent, premj)
						expo++
						if ent.Cmp(un) == 0 {
							matrexp[nblisse][j] = expo
							if (expo & 1) == 1 {
								matr[nblisse].SetBit(matr[nblisse], j, 1)
							}
							copy(matrexp[nblisse][j+1:], zeros[:tailprem-j-1])
							for colIdx := j + 1; colIdx < col; colIdx++ {
								matr[nblisse].SetBit(matr[nblisse], colIdx, 0)
							}
							break
						}
					} else {
						matrexp[nblisse][j] = expo
						if (expo & 1) == 1 {
							matr[nblisse].SetBit(matr[nblisse], j, 1)
						}
						expo = 0
						j++
						if j == tailprem {
							nblisse--
							nbfaux++
							break
						}
						premj = big.NewInt(int64(prem[j]))
					}
				}

				if nblisse == (li - 1) {
					nblisse++
					break
				}
			}
		}

		if nb%20 == 0 {
			fmt.Printf("\rmpqs...   relations: %d(%d)=%d%%          ", nblisse, nbfaux, (nblisse*100)/(tailprem+sup))
		}
	}

	T := make([]*big.Int, li)
	bonPiv := new(big.Int)
	for i := 0; i < li; i++ {
		T[i] = new(big.Int)
		bonPiv.SetBit(bonPiv, i, 1)
	}
	for i := 0; i < li; i++ {
		T[i].SetBit(T[i], i, 1)
	}

	var piv int
	fmt.Print("Gauss")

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
		j2 = -1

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

	ligneExp := make([]int, col)

	for i := col; i < li; i++ {
		prodQ := new(big.Int).Set(un)
		ent = ONE
		inter = ONE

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
		fact = gcd(diff, val)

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
