
// Added JGW 2005-05-05
// Wanless Factorize, Wanless Extended Factorize
// copyright 2000 James Wanless. All rights reserved.

// Added JGW 2006-04-25
// Fermat probable primality test

// Added Luc Maranget 2014-09-16
// MPQS


import java.math.BigInteger;
import java.util.BitSet;
import java.util.Random;
import java.util.Date;
import java.util.Scanner;

public class superfac323 {

	// Declare ZERO so we don't have to write BigInteger.ZERO every time, etc
	static final BigInteger ZERO = new BigInteger("0");
	static final BigInteger ONE = new BigInteger("1");
	static final BigInteger TWO = new BigInteger("2");
	static final BigInteger THREE = new BigInteger("3"); 
	static final BigInteger TEN = new BigInteger("10"); 
	static final BigInteger HUNDRED = new BigInteger("100"); 
	static final BigInteger THOUSAND = new BigInteger("1000"); 
	static final BigInteger TENTHOUSAND = new BigInteger("10000"); 
	static final BigInteger BILLION = new BigInteger("1000000000"); 

	static BigInteger n = new BigInteger("0");

	static BigInteger d = new BigInteger("0");

	static String s;

	static int olds1 = 0;
	static int s1 = 0;
	
	class point {
		public BigInteger x;
		public BigInteger y;
		
		public point(BigInteger x, BigInteger y) {
			this.x = x;
			this.y = y;
		}
	};

	public static void main (String args[])
		throws java.io.IOException {

		char c;
		String sInput;

		Date d;
		long starttime;
		long finishtime;
		long duration;
		
		Scanner reader = new Scanner(System.in);

//		while (true) {

		superfac323 superfac323inst = new superfac323();

			
			sInput = reader.nextLine();

			if (sInput.charAt(0) == 'f' || sInput.charAt(0) == 'F') {
				s = sInput.substring(1).trim();

				s1 = 0;
				olds1 = 0;
				n = superfac323inst.eval(s);

				System.out.println('[' + n.toString() + ']');
			}
			else {
				n = new BigInteger(sInput);
			}

			d = new Date();
			starttime = d.getTime();

			superfac323inst.factorize(n);			
			
			d = new Date();
			finishtime = d.getTime();

			duration = (finishtime-starttime)/1000;

			System.out.println("duration: " + duration + " seconds");

			System.out.println();
//		}
	}

	public BigInteger eval(String s) {
		BigInteger oldn0 = new BigInteger("0");
		BigInteger oldn1 = new BigInteger("0");
		BigInteger oldn2 = new BigInteger("0");
		BigInteger n = new BigInteger("0");

		char oldop0 = 0;
		char oldop1 = 0;
		char oldop2 = 0;
		char op = 0;

		while (s1 < s.length()) {
			switch (s.charAt(s1)) {
				case '(':
				case '[':
				case '{':
					s1++;
					n = eval(s);
					break;

				case '0':
				case '1':
				case '2':
				case '3':
				case '4':
				case '5':
				case '6':
				case '7':
				case '8':
				case '9':
					n = readNum(s);
					break;

				default:
					break;
			}
			if (s1 < s.length()) {
				switch (s.charAt(s1)) {

				case ')':
				case ']':
				case '}':
				case '!':
				case '#':
				case 'r':
				case 'R':
				case '^':
				case '*':
				case '/':
				case '%':
				case '+':
				case '-':
					op = s.charAt(s1);
					s1++;
					break;

				default:
					break;
				}
			}
			else
				op = 0;


			switch (op) {
				case 0:
				case ')':
				case ']':
				case '}':
					n = evalPower(oldn2, n, oldop2);
					n = evalProduct(oldn1, n, oldop1);
					n = evalSum(oldn0, n, oldop0);
					return n;

				case '!':
				case '#':
					n = evalFact(n, op);
					break;

				case 'r':
				case 'R':
					n = readNum(s);
					n = evalRand(op, n);
					break;

				case '^':
					n = evalPower(oldn2, n, oldop2);
					oldn2 = n;
					oldop2 = op;
					break;

				case '*':
				case '/':
				case '%':
					n = evalPower(oldn2, n, oldop2);
					oldop2 = 0;
					n = evalProduct(oldn1, n, oldop1);
					oldn1 = n;
					oldop1 = op;
					break;

				case '+':
				case '-':
					n = evalPower(oldn2, n, oldop2);
					oldop2 = 0;
					n = evalProduct(oldn1, n, oldop1);
					oldop1 = 0;
					n = evalSum(oldn0, n, oldop0);
					oldn0 = n;
					oldop0 = op;
					break;
				default:
					break;
			}
		}
		return n;
	}
	
	BigInteger readNum(String s) {
		olds1 = s1;
		while (s1 < s.length() && Character.isDigit(s.charAt(s1)))
			s1++;
		BigInteger n = new BigInteger(s.substring(olds1, s1));

		return n;
	}

	BigInteger evalRand(char op, BigInteger oldn) {
		BigInteger n = new BigInteger("1");

		switch (op) {
		case 'r':
		case 'R':
			Random r = new Random();

			n = new BigInteger(oldn.intValue(), r);
			break;

		default:
			n = oldn;
			break;
		}
		return n;
	}

	BigInteger evalFact(BigInteger oldn, char op) {
		BigInteger n = new BigInteger("1");
		BigInteger i = new BigInteger("1");
		BigInteger j = new BigInteger("1");
		boolean prime = true;

		switch (op) {
		case '!':
			for (i = ONE; i.compareTo(oldn) <= 0; i = i.add(ONE))
				n = n.multiply(i);
			break;

		case '#':
			for (i = ONE; i.compareTo(oldn) <= 0; i = i.add(ONE)) {
				prime = true;
				for (j = TWO; (prime == true) && (j.multiply(j).compareTo(i) <= 0); j = j.add(ONE))
					if (i.remainder(j).compareTo(ZERO) == 0)
						prime = false;
				if (prime == true)
					n = n.multiply(i);
			}
			break;

		default:
			n = oldn;
			break;
		}
		return n;
	}

	BigInteger evalPower(BigInteger oldn, BigInteger n1, char op) {
		BigInteger n = new BigInteger("0");

		switch (op) {
		case '^':
			n = oldn.pow(n1.intValue());
			break;
		default:
			n = n1;
			break;
		}
		return n;
	}

	BigInteger evalProduct(BigInteger oldn, BigInteger n1, char op) {
		BigInteger n = new BigInteger("0");

		switch (op) {
		case '*':
			n = oldn.multiply(n1);
			break;
		case '/':
			n = oldn.divide(n1);
			break;
		case '%':
			n = oldn.remainder(n1);
			break;
		default:
			n = n1;
			break;
		}
		return n;
	}

	BigInteger evalSum(BigInteger oldn, BigInteger n1, char op) {
		BigInteger n = new BigInteger("0");

		switch (op) {
		case '+':
			n = oldn.add(n1);
			break;
		case '-':
			n = oldn.subtract(n1);
			break;
		default:
			n = n1;
			break;
		}
		return n;
	}

	public boolean isprime(BigInteger n) {
		superfac323 superfac323inst = new superfac323();

		if (n.bitLength() < 20)
			return superfac323inst.brutep(n);
		else
			return superfac323inst.fermat(n);
	}

	boolean brutep(BigInteger n) {
		BigInteger a = new BigInteger("2");

		System.out.print("brutep:  ");

		while (a.multiply(a).compareTo(n) <= 0) {
			if (n.remainder(a).compareTo(ZERO) == 0)
				return false;
			else
				a = a.add(ONE);
		}

		return true;
	}


	boolean fermat(BigInteger n) {
		boolean prime = false;
		BigInteger T = new BigInteger("1");
		BigInteger a = new BigInteger("2");

		System.out.print("fermat:  ");

		// workaround - apparent java bug in modPow - JGW
			if (n.compareTo(TWO) < 0)
				return false;

			if (n.remainder(TWO).compareTo(ZERO) == 0) {
				return false;
			}
		// end workaround		

		T = n;

		while (a.compareTo(HUNDRED) < 0 && T.compareTo(n) == 0) {
			T = n.gcd(a.modPow(n, n).subtract(a));
			a = a.add(ONE);
		}

		if (T.compareTo(n) < 0)
			prime = false;
		else
			prime = true;

		return prime;
	}

	public boolean factorize(BigInteger n) {
		BigInteger factor = new BigInteger("1");
		boolean prime = false;

		if (isprime(n)) {
			prime = true;
			System.out.println(n);
			return prime;
		}

		System.out.print('\r' + "wanless...          ");
		factor = factorizewanless(n, THREE);

		if (factor.compareTo(ONE) > 0 && factor.compareTo(n) < 0) {
			System.out.println();
			factorize(factor);
			factorize(n.divide(factor));
		}

		else {

		System.out.print('\r' + "brute...          ");
		factor = factorizebrute(n);

		if (factor.compareTo(ONE) > 0 && factor.compareTo(n) < 0) {
			System.out.println();
			factorize(factor);
			factorize(n.divide(factor));
		}
		
		else {
			
		//		System.out.print('\r' + "mpqs...          ");
		factor = factorizempqs(n);
			
		if (factor.compareTo(ONE) > 0 && factor.compareTo(n) < 0) {
			System.out.println();
			factorize(factor);
			factorize(n.divide(factor));
		}
			
		else {
				
		//		System.out.print('\r' + "ecm...          ");
		factor = factorizeecm(n);
				
		if (factor.compareTo(ONE) > 0 && factor.compareTo(n) < 0) {
			System.out.println();
			factorize(factor);
			factorize(n.divide(factor));
		}
				
		else {

		System.out.print('\r' + "wanless...          ");
		factor = factorizewanless(n, TENTHOUSAND);

		if (factor.compareTo(ONE) > 0 && factor.compareTo(n) < 0) {
			System.out.println();
			factorize(factor);
			factorize(n.divide(factor));
		}

		else {

//		System.out.print('\r' + "wanless ext...          ");
		factor = factorizewe(n);

		if (factor.compareTo(ONE) > 0 && factor.compareTo(n) < 0) {
			System.out.println();
			factorize(factor);
			factorize(n.divide(factor));
		}

		else {

		prime = false;
		System.out.println("composite" + '\t' + n);

		}
		}
		}
		}
		}
		}

		return prime;

	}

	BigInteger factorizewanless(BigInteger n, BigInteger extent) {
		BigInteger T = new BigInteger("1");
		BigInteger a = new BigInteger("2");

		// workaround - apparent java bug in modPow - JGW
		if (n.compareTo(TWO) < 0)
			return ONE;

		if (n.remainder(TWO).compareTo(ZERO) == 0) 
			return TWO;
		// end workaround		

		while (a.multiply(a).compareTo(n) <= 0 && (T.compareTo(ONE) == 0 || T.compareTo(n) == 0) && a.compareTo(extent) < 0) {
			T = n.gcd(a.modPow(n, n).subtract(a));
			a = a.add(TWO);
		}

		return T;
	}

	BigInteger factorizebrute(BigInteger n) {
		BigInteger a = new BigInteger("2");

		while (a.compareTo(TENTHOUSAND) < 0 && a.multiply(a).compareTo(n) <= 0) {
			if (n.remainder(a).compareTo(ZERO) == 0)
				return a;
			else
				a = a.add(ONE);
		}

		return n;
	}

	BigInteger factorizewe(BigInteger n) {
		BigInteger T = new BigInteger("1");
		BigInteger a = new BigInteger("2");
		BigInteger b = new BigInteger("1");
		BigInteger i = new BigInteger("1");
		BigInteger wanless = new BigInteger("2");
		
		BigInteger nbits = new BigInteger("1");
		BigInteger prodA = new BigInteger("1");
		BigInteger basestested = new BigInteger("0");

		// workaround - apparent java bug in modPow - JGW
		if (n.compareTo(TWO) < 0)
			return ONE;

		if (n.remainder(TWO).compareTo(ZERO) == 0) 
			return TWO;
		// end workaround		

		while (wanless.compareTo(n) < 0) {
			wanless = wanless.multiply(TWO);
			nbits = nbits.add(ONE);
		}

		while (T.compareTo(ONE) == 0 || T.compareTo(n) == 0) {
			basestested = basestested.add(ONE);
			for (i = ONE; i.compareTo(nbits) <= 0; i = i.add(ONE)) {
				prodA = prodA.multiply(a);
				prodA = modpos(prodA, n);
				a = a.add(ONE);
			}
			
			System.out.print('\r' + "wanless ext...   base#" + basestested.toString());
			
			b = prodA.modPow(wanless, n);
			T = n.gcd(b.modPow(n, n).subtract(b));
		}
		
		System.out.print('\t' + "[prodA=" + prodA.toString() + "]");
		
		return T;
	}

	
	BigInteger rand2()
	/* returns Java pseudo-random number of 100-bits */
	{
		Random r = new Random();
		
		n = new BigInteger(50, r);
		return n;
	}
	
	
	BigInteger gcd(BigInteger a, BigInteger b)
	/* returns greatest common divisor of a and b */
	{
		BigInteger n = new BigInteger("1");

		n = a.gcd(b);
		return n;
	}
	
	BigInteger nextp(BigInteger n)
	/* returns next prime after n */
	{
		BigInteger p = new BigInteger("1");
		
		p = n;
		do {
			p = p.add(ONE);
		} while (!p.isProbablePrime(10));			
		return p;
	}
	
	BigInteger inverse(BigInteger a, BigInteger b)
	/* returns inverse of a modulo b or 0 if it does not exist */
	{
		BigInteger n = new BigInteger("1");
		
		n = a.modInverse(b);
		return n;
	}

	BigInteger modpos(BigInteger a, BigInteger b)
	/* returns a modulo b, strictly non-negative */
	{
		BigInteger n = new BigInteger("1");
		
		n = a.mod(b);
		if (n.compareTo(ZERO) < 0)
			n = n.add(b);
		return n;
	}
	
	
	int addition_1(BigInteger n, point P1, point P2, point P3)
	/* affine coords */
	/* returns 1 if P1 = -P2 therefore P1 + P2 = O, 0 otherwise */
	/* P1 != P2 */
	{
		BigInteger delta_x = new BigInteger("0");
		BigInteger delta_y = new BigInteger("0");
		BigInteger m = new BigInteger("0");
		
		delta_x = modpos((P2.x).subtract(P1.x), n);
		delta_y = modpos((P2.y).subtract(P1.y), n);
		
		if ((P1.x).compareTo(P2.x) == 0
			&& ((P1.y).add(P2.y).compareTo(ZERO) == 0
				|| (P1.y).add(P2.y).compareTo(n) == 0
					|| (P1.y).add(P2.y).compareTo(n.multiply(TWO)) == 0)) {
			P3.x = ZERO;
			P3.y = ONE;
			return 1;
		}
		
		/* calculate m = (y2 - y1)(x2 - x1) ^ -1 mod n */
		m = modpos(delta_y.multiply(inverse(delta_x, n)), n);
		
		/* calculate x3 = m ^ 2 - (x1 + x2) mod n */
		P3.x = modpos(m.multiply(m).subtract((P1.x).add(P2.x)), n);
		
		/* calculate y3 = m(x1 - x3) - y1 mod n */
		P3.y = modpos(m.multiply((P1.x).subtract(P3.x)).subtract(P1.y), n);
		
		return 0;
	}
	
	void addition_2(BigInteger a, BigInteger n, point P1, point P3)
	/* affine coords */
	/* P1 == P2 */
	{
		BigInteger m = new BigInteger("0");
		
		/* calculate m = (3x1 ^ 2 + a)(2y1) ^ -1 mod n */
		m = modpos((THREE.multiply(P1.x).multiply(P1.x).add(a)).multiply(inverse(TWO.multiply(P1.y), n)), n);
		
		/* calculate x3 = m ^ 2 - 2x1 mod n */
		P3.x = modpos(m.multiply(m).subtract(TWO.multiply(P1.x)), n);
		
		/* calculate y3 = m(x1 - x3) - y1 mod n */
		P3.y = modpos(m.multiply((P1.x).subtract(P3.x)).subtract(P1.y), n);
	}
	
	int multiply(BigInteger a, BigInteger q1, BigInteger n, point P, point R)
	/* binary ladder */
	/* returns -1 if O encountered, 0 if divisor not found, 1 otherwise */
	{
		int value = 1;
		BigInteger k = new BigInteger("0");
		point A = new point(new BigInteger("0"), new BigInteger("0"));
		point B = new point(new BigInteger("0"), new BigInteger("0"));
		point C = new point(new BigInteger("0"), new BigInteger("0"));

//		System.out.println("reached point M1");

		/*  A = P */
		A.x = P.x;
		A.y = P.y;
		/* B = O = (0, 1) the point at infinity */
		B.x = ZERO;
		B.y = ONE;
		
		k = q1;

//		System.out.println("reached point M2");
		
		while (value != 0 && k.compareTo(ZERO) > 0) {
			
//			System.out.println("k=" + k.toString());
			
			if (k.remainder(TWO).compareTo(ZERO) != 0) {
				d = gcd(modpos((B.x).subtract(A.x), n), n);
				
				k = k.subtract(ONE);
				if (d.compareTo(ONE) == 0 || d.compareTo(n) == 0) value = 1; else value = 0;
				
				if ((A.x).compareTo(ZERO) == 0 && (A.y).compareTo(ONE) == 0);
				else if ((B.x).compareTo(ZERO) == 0 && (B.y).compareTo(ONE) == 0) {B.x = A.x; B.y = A.y;}
				else if (value == 1) {
					addition_1(n, A, B, C);
					B.x = C.x;
					B.y = C.y;
				}
			}
			else {
				d = gcd(modpos(TWO.multiply(A.y), n), n);
				
				k = k.shiftRight(1);
				if (d.compareTo(ONE) == 0 || d.compareTo(n) == 0) value = 1; else value = 0;
				
				if (value == 1) {
					addition_2(a, n, A, C);
					A.x = C.x;
					A.y = C.y;
				}
			}
		}
		
//		System.out.println("reached point M3");
		
		R.x = B.x;
		R.y = B.y;
		R.x = modpos(R.x, n);
		R.y = modpos(R.y, n);
		
		if (R.x.compareTo(ZERO) == 0 && R.y.compareTo(ONE) == 0) return -1;
		if (value == 1) return 0; else return 1;
	}
	
	BigInteger factorizeecm(BigInteger n)
	{
		int found = 0;
		long curve = 0;

		BigInteger B = new BigInteger("0");
		BigInteger l = new BigInteger("0");
		BigInteger q = new BigInteger("0");
		BigInteger q1 = new BigInteger("0");
		BigInteger newq = new BigInteger("0");

		BigInteger a = new BigInteger("0");
		BigInteger g = new BigInteger("0");
		
		point X = new point(new BigInteger("0"), new BigInteger("0"));
		point Y = new point(new BigInteger("0"), new BigInteger("0"));
		
//		System.out.println("...running ecm on n=" + n.toString());
		
		if (n.remainder(TWO).compareTo(ZERO) == 0)
			return TWO;
		if (n.remainder(THREE).compareTo(ZERO) == 0)
			return THREE;
		
		if (n.compareTo(ONE) == 0)
			return ONE;

		B = THOUSAND;
		
		do {
			
			do {
				a = rand2();
				X.x = ZERO;
				X.y = ONE;

//				System.out.println("X=(" + X.x.toString() + "," + X.y.toString() + ")");

				curve++;
				System.out.print('\r' + "ecm...   B=" + B.toString() + ", curve#" + curve + ", a=" + a.toString() + "          ");
				
				newq = TWO;
				for (; newq.compareTo(B) < 0 && found != 1;) {
					q = newq;
					q1 = q;
					l = B.divide(q);
					while (q1.compareTo(l) <= 0)
						q1 = q1.multiply(q);
					
//					System.out.println("reached point 1");
					
//					if (d.compareTo(ZERO) > 0) System.out.println("before-d=" + d.toString());
					
					found = multiply(a, q1, n, X, Y);

//					if (d.compareTo(ZERO) > 0) System.out.println("after-d=" + d.toString());

//					System.out.println("reached point 2");
					
					X.x = Y.x;
					X.y = Y.y;

//					System.out.println("X=" + X.x.toString() + "," + X.y.toString() + ")");

					newq = nextp(q);
				}
				
				g = gcd(d, n);
				
//				System.out.println("g=" + g.toString() + ", d=" + d.toString() + ", n=" + n.toString());
				
			} while (curve < 50 && (g.compareTo(ONE) == 0 || g.compareTo(n) == 0));
			
			B = B.multiply(TEN);
			curve = 0;
			
		} while (B.compareTo(BILLION) <= 0 && (g.compareTo(ONE) == 0 || g.compareTo(n) == 0));
		
		return g;
	}
	
	/* Integer square root
	 Returns the largest integer whose square is less than or equal to in
	 [Newton's method]
	 */
	BigInteger sqrt(BigInteger in) {
		BigInteger out = new BigInteger("0");
		
		BigInteger factor1 = new BigInteger("0");
		BigInteger factor2 = new BigInteger("0");
		BigInteger swapfactor = new BigInteger("0");
		
		factor1 = ONE;
		factor2 = in;
		
		do {
			factor1 = (factor1.add(factor2)).divide(TWO);
			factor2 = in.divide(factor1);
			
			if (factor1.compareTo(factor2) > 0) {
				swapfactor = factor1;
				factor1 = factor2;
				factor2 = swapfactor;
			}
		} while ((factor2.subtract(factor1)).compareTo(ONE) > 0);
		
		out = factor1;
		
		return out;
	}

	/*
	 Calculates Legendre symbol (n/p)
	 For p prime:
	 - (n/p) = 0, iff p divides n.
	 Else, 
	 - (n/p) = 1  ,iff n is a quadratic residue modulo p.
	 - (n/p) = -1 ,iff n is not a quadratic residue modulo p.
	 */
	int legendre(BigInteger n, BigInteger p) {
		BigInteger a = n.remainder(p) ;
		BigInteger m = p ;
		int t = 1 ;
		
		while (!a.equals(BigI(0))) {
			BigInteger k = m.remainder(BigI(8)) ;
			boolean zyva = k.equals(BigI(3)) || k.equals(BigI(5)) ;
			
			while ((a.remainder(BigI(2))).equals(BigI(0))) {
				a = a.divide(TWO) ;
				if (zyva)
					t = -t ;
			}
			BigInteger swap = a ; a = m ; m = swap ;
			BigInteger x = a.remainder(BigI(4)), y = m.remainder(BigI(4)) ;
			if (x.equals(BigI(3)) && x.equals(y))
				t = -t ;
			a = a.remainder(m) ;
		}
		if (m.equals(BigI(1)))
			return t ;
		else
			return 0 ;
	}
	
	int multMod(int x, int y, int m) {
		long w = (long)x * (long)y ;
		return (int)(w % m) ;
	}
	
	int powMod(int x, int k, int m) {
		if (k == 0)
			return 1 ;
		else {
			int r = powMod(x, k/2, m) ;
			r = multMod(r, r, m) ;
			if (k % 2 == 0)
				return r ;
			else
				return multMod(x, r, m) ;
		}
	}
	
	/*
	 Calculates a solution to the equation x^2 = n (mod p).
	 
	 Important:
	 We presume such a solution exists, ie
	 n is a quadratic residue modulo p.
	 [Shanks-Tonelli algorithm.]
	 */
	BigInteger sqrtMod(BigInteger n, BigInteger p) {
		BigInteger a = n.remainder(p);
		if (p.remainder(BigI(4)).equals(BigI(3))) {
			return a.modPow((p.add(BigI(1))).shiftRight(2), p) ;
		} else {
			int d ;
			do {
				d = 2+Integer.parseInt(""+Math.round(Math.random()*1000)) ;
			} while (legendre(BigI(d),p)==1) ;
			int s = 0 ;
			BigInteger t = p.subtract(BigI(1));
			while (t.mod(BigI(2)).equals(BigI(0))) {
				s++ ; t=t.shiftRight(1);
			}
			BigInteger A =a.modPow(t,p) ;
			BigInteger D =BigI(d).modPow(t,p) ;
			int m = 0 ;
			BigInteger ADpowM = A ;
			int twoPowI = 1 ;
			BigInteger D2 = D ;
			for (int exp = 1 << s-1 ; exp !=0 ;
				 exp >>>= 1, twoPowI <<= 1, D2 =D2.multiply(D2).remainder(p)) {
				if (ADpowM.modPow(BigI(exp),p).equals(p.subtract(BigI(1)))) {
					m += twoPowI ;
					ADpowM =ADpowM.multiply(D2).remainder(p);
				}
			}
			return (a.modPow(t.add(BigI(1)).shiftRight(1), p).multiply(D.modPow(BigI(m>>1), p))).remainder(p) ;
		}
	}
	
	byte log2(int n){      // returns log to base 2 of n    
		int k=n;
		byte log=1;
		while (k!=1) {
			k>>=1;  // k=k/2
			log++;
		}
		return log;
	}
	
	boolean prima(int i){
		if (i==2)return true;
		if (i==3)return true;
		if (i==5)return true;
		final int rac=(int)Math.sqrt(i)+1;
		int k;
		for (k=2;k!=rac;k++)
			if (i%k==0)break;	
		if (k==rac)return true;
		return false;
	}
	
	BigInteger BigI(int i){
		return(BigInteger.valueOf(i));
	}
	
	// Calculates (racine+i)^2-n
	BigInteger f(long i,BigInteger racine,BigInteger n){  
		BigInteger k=racine.add(BigInteger.valueOf(i));
		return k.multiply(k).subtract(n);
	}
	
	// Returns x^k
	BigInteger Pow(int x,int k){ 
		if (k == 0)
			return BigI(1);
		else {
			BigInteger r=Pow(x, k/2) ;
			r=r.multiply(r);
			if (k % 2 == 0)
				return r ;
			else
				return r.multiply(BigI(x)) ;
		}
	}
	
	BigInteger factorizempqs(BigInteger n) {
		final int taille=300000;
		//final int base=41903;
		final double ln2=Math.log(2);
		final int sup=30;
		final int min=10;
		final int tailleM1=taille-1;
		final BigInteger un=BigI(1);
		final BigInteger zero=BigI(0);
		final int multiplier=1;
		int tailprem=1,j,j2,k,nblisse=-1,nb=0,nbfaux=0,premi,racPrem,tmp;
		BigInteger inter,ent,racine,fact,premj,carre,a,q,b,facto,ainv,b0,b1,h;

		BigInteger out = new BigInteger("1");
		if (n.bitLength() < 100 || n.bitLength() > 250)
			return n;
		
		n=n.multiply(BigI(multiplier));
		final double lnN=Math.log(n.doubleValue());
		final double temp=4*Math.exp(Math.sqrt(lnN*Math.log(lnN)/12));
		final int base=(int)(temp*Math.log(temp));
//		System.out.println(base);
		byte expo,ajout,borne;
		
//		long deb=System.currentTimeMillis();
		
		
		q=sqrt(sqrt(BigI(2).multiply(n)).divide(BigI(taille)));
		racine=sqrt(n).add(un);
//		System.out.println(n.divide(BigI(multiplier)));
		for (int i=2;i<=base;i++)
			if (prima(i)&&legendre(n,BigI(i))==1)tailprem++;
		int[] prem=new int [tailprem+1];
		tailprem=1;
		prem[0]=-1;
		for (int i=2;i<=base;i++)
			if (prima(i)&&legendre(n,BigI(i))==1) {
				prem[tailprem]=i;
				tailprem++;
			}
		final int li=tailprem+sup,col=tailprem;
		final int liM1=li-1;
		BigInteger[] tab =new BigInteger[li];
		BigInteger[] tabQ=new BigInteger[li];
		byte[][] matrexp=new byte [li][col];
		BitSet[]matr=new BitSet[li];
		{
			BigInteger[] tsqrt=new BigInteger [col];
			byte[] log2=new byte[col];
			byte[] w=new  byte [taille]; 
			byte[] zeros=new byte [taille];		
			for (int i=0;i<taille;i++)zeros[i]=0; 
			for (int i=0;i<li;i++)matr[i]=new BitSet(col); 
			for (int i=min;i!=tailprem;i++){
				premi=prem[i];
				tsqrt[i]=sqrtMod(n,BigI(premi));
				log2[i]=(byte)Math.ceil(Math.log(premi)/ln2);
			}
//			System.out.println(tailprem+" "+base);
			while (nblisse<li){   // until we have enough residues
				nb++;
				q=nextp(q);
				while (legendre(n,q)!=1)q=nextp(q);
				a=q.pow(2);
				b0=sqrtMod(n,q);
				h=(n.subtract(b0.pow(2))).divide(q);
				b1=(h.multiply((BigI(2).multiply(b0)).modInverse(q))).mod(q);
				b=(b0.add(b1.multiply(q))).remainder(a);
				if ((b.remainder(BigI(2))).equals(BigI(0)))b=a.subtract(b);
				borne=(byte)(racine.multiply(BigI(taille)).bitLength()-log2(base));
				System.arraycopy(zeros,0,w,0,taille);
				for(k=min;k!=tailprem-1;k++){
					premi=prem[k];
					ajout=log2[k];
					ainv=a.modInverse(BigI(premi));
					j =((ainv.multiply(tsqrt[k].subtract(b))).mod(BigI(premi))).intValue();
					j2=((ainv.multiply(tsqrt[k].negate().subtract(b))).mod(BigI(premi))).intValue();
					if (j<j2){
						tmp=j2;
						j2=j;
						j=tmp;
					}
					j2=j-j2;
					while (j<taille){
						w[j]+=ajout;
						w[j-j2]+=ajout;
						j+=premi;
					}
				}
				for (int i=0;i<taille;i++){
					for(;w[i]<borne;i++)if (i==tailleM1)break;
					if (i==taille)break;
					if (w[i]>=borne) { // smooth - all its factors are less than b
						nblisse++;
						facto=(a.multiply(BigI(i))).add(b);
						ent=((facto.pow(2)).subtract(n)).divide(a);
						// we factorize it
						matr[nblisse].clear();
						if (ent.compareTo(zero)<0){
							ent=ent.negate();
							matrexp[nblisse][0]=1;
							matr[nblisse].set(0);
						}else{
							matrexp[nblisse][0]=0;
						}
						tab [nblisse]=facto;
						tabQ[nblisse]=q;
						j=1;expo=0;premj=BigI(2);
						while(true){
							if (ent.remainder(premj).equals(zero)){
								ent=ent.divide(premj);
								expo++;
								if (ent.equals(un)){
									matrexp[nblisse][j]=(byte)expo;
									// we must write the last exponent
									if ((expo&1)==1)matr[nblisse].set(j);
									System.arraycopy(zeros,0,matrexp[nblisse],j+1,tailprem-j-1);
									for (j++;j<col;j++)matr[nblisse].clear(j);
									break;  // the factorization is complete
								}
							}
							else{
								matrexp[nblisse][j]=(byte)expo;
								if ((expo&1)==1)matr[nblisse].set(j);
								expo=0;
								j++;
								if (j==tailprem){
									nblisse--;
									nbfaux++;
									break;
									// the prime numbers of the base have been run through, the number isn't smooth
								}
								premj=BigInteger.valueOf(prem[j]);
							}
						}
						if (nblisse==(li-1)){   
							// we have found all the sufficient relations
							nblisse++;
							break;
						}
					}
				}
				if (nb%20==0)
//					System.out.print("Done : "+nblisse+"("+nbfaux+")="+(nblisse*100)/(tailprem+sup)+"%	\r");
					System.out.print('\r' + "mpqs...   relations: "+nblisse+"("+nbfaux+")="+(nblisse*100)/(tailprem+sup)+"%          ");
			} }
/*		System.out.println("");
		System.out.println("Sieve finished with "+nbfaux+" false");
		System.out.println("Sieve finished in "+(System.currentTimeMillis()-deb)+" ms");
		System.out.println("Total relations "+((long)nb*(long)taille)/li+" values");
		System.out.println("Sieve on "+nb*2+" polynomials");
*/		
		BitSet[]T=new BitSet[li];
		BitSet bonPiv=new BitSet(li);
		j=0;
		for (int i=0;i<li;i++){
			T[i]=new BitSet(li);
			bonPiv.set(i);
			for (int l=0;l<li;l++)
				T[i].clear(l);
		}
		for (int i=0;i<li;i++) T[i].set(i);			// T becomes an identity matrix
		int piv,rech;
		System.out.print("Gauss");

		for (int m=0;m<col;m++){  // we are doing a Gauss elimination
			piv=0;
			while(true){
				try{
					while (!matr[piv].get(m)) piv++;
				}
				catch(Exception e){piv=-1;}; 
				if (piv==-1) break;
				if (bonPiv.get(piv))break;
				piv++;
			};
			if (piv==-1)continue;
			bonPiv.clear(piv);
			j2=-1;
			while (true){
				if (j2==liM1)break;
				j2++;
				try{
					while (!matr[j2].get(m))j2++;
				}
				catch(Exception e){j2=-1;}  // table bounds exceeded
				if (j2==-1)break;
				if (j2!=piv){
					matr[j2].xor(matr[piv]);
					T[j2].xor(T[piv]);
				}
			}
		}
		for(int i=0;i!=li;i++)matr[i]=new BitSet(0);
		for(int i=0;i!=col;i++)T  [i]=new BitSet(0);
//		System.out.println("Gauss elimination finished");
		int []ligneExp=new int [col];
		for (int i=col;i<li;i++){
			BigInteger prodQ=un;
			ent=BigI(1);inter=BigI(1);
			for (int l=0;l<col;l++)ligneExp[l]=0;
			for (int l=0;l<li;l++)
				if (T[i].get(l)){
					ent=(ent.multiply(tab[l])).mod(n);
					for (int m=0;m<col;m++)ligneExp[m]+=matrexp[l][m];
					prodQ=(prodQ.multiply(tabQ[l])).remainder(n);
				}
			for (int l=0;l<col;l++)
				inter=(inter.multiply(Pow(prem[l],ligneExp[l]/2))).remainder(n);
			fact=n.gcd(ent.subtract(inter.multiply(prodQ)));
			if((!fact.equals(un))&&(!fact.equals(n))){
				if (fact.equals(BigI(multiplier)))continue;
				if ((n.divide(fact)).equals(BigI(multiplier)))continue;
				if (fact.mod(BigI(multiplier)).equals(zero)) {
					out = fact.divide(BigI(multiplier));
//					System.out.println((fact.divide(BigI(multiplier)))+"*"+n.divide(fact));
				}
				else {
					out = fact;
//					System.out.println((fact)+"*"+((n.divide(fact)).divide(BigI(multiplier))));
				}
				break;
			}
		}
//		System.out.println((System.currentTimeMillis()-deb)+" milliseconds");
		return out;
	}




}
