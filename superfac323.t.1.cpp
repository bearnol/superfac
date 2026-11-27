// Ported from Java to C++ using GMP++ (gmpxx) + C++17 threads
// Copyright (c) 2000 James Wanless, 2014 Luc Maranget

#include <atomic>
#include <cctype>
#include <chrono>
#include <cmath>
#include <cstdint>
#include <iostream>
#include <mutex>
#include <random>
#include <string>
#include <thread>
#include <vector>
#include <gmpxx.h>

class Superfac323 {
public:
    struct Point {
        mpz_class x;
        mpz_class y;
        Point(mpz_class x_val = 0, mpz_class y_val = 0) : x(x_val), y(y_val) {}
    };

    mpz_class n = 0;
    std::string s;
    size_t s1 = 0;
    size_t olds1 = 0;
    unsigned int num_threads = 0;

    // Constants
    const mpz_class ZERO = 0;
    const mpz_class ONE = 1;
    const mpz_class TWO = 2;
    const mpz_class THREE = 3;
    const mpz_class TEN = 10;
    const mpz_class HUNDRED = 100;
    const mpz_class THOUSAND = 1000;
    const mpz_class TENTHOUSAND = 10000;
    const mpz_class BILLION = 1000000000;

    mutable std::mutex cout_mtx;
    std::atomic<uint64_t> rng_counter{1};

    explicit Superfac323(unsigned int threads = 0) {
        if (threads == 0) {
            unsigned int hw = std::thread::hardware_concurrency();
            num_threads = (hw > 0) ? hw : 4;
        } else {
            num_threads = threads;
        }
    }

    template <typename Fn>
    void log_line(Fn&& fn) const {
        std::lock_guard<std::mutex> lock(cout_mtx);
        fn(std::cout);
        std::cout << std::flush;
    }

    mpz_class eval(const std::string& str) {
        mpz_class oldn0 = 0, oldn1 = 0, oldn2 = 0, n_val = 0;
        char oldop0 = 0, oldop1 = 0, oldop2 = 0, op = 0;

        while (s1 < str.length()) {
            switch (str[s1]) {
                case '(': case '[': case '{':
                    s1++;
                    n_val = eval(str);
                    break;
                case '0': case '1': case '2': case '3': case '4':
                case '5': case '6': case '7': case '8': case '9':
                    n_val = readNum(str);
                    break;
                default:
                    s1++;
                    break;
            }
            if (s1 < str.length()) {
                switch (str[s1]) {
                    case ')': case ']': case '}': case '!': case '#':
                    case 'r': case 'R': case '^': case '*': case '/':
                    case '%': case '+': case '-':
                        op = str[s1];
                        s1++;
                        break;
                    default:
                        op = 0;
                        break;
                }
            } else {
                op = 0;
            }

            switch (op) {
                case 0: case ')': case ']': case '}':
                    n_val = evalPower(oldn2, n_val, oldop2);
                    n_val = evalProduct(oldn1, n_val, oldop1);
                    n_val = evalSum(oldn0, n_val, oldop0);
                    return n_val;
                case '!': case '#':
                    n_val = evalFact(n_val, op);
                    break;
                case 'r': case 'R':
                    n_val = readNum(str);
                    n_val = evalRand(op, n_val);
                    break;
                case '^':
                    n_val = evalPower(oldn2, n_val, oldop2);
                    oldn2 = n_val;
                    oldop2 = op;
                    break;
                case '*': case '/': case '%':
                    n_val = evalPower(oldn2, n_val, oldop2);
                    oldop2 = 0;
                    n_val = evalProduct(oldn1, n_val, oldop1);
                    oldn1 = n_val;
                    oldop1 = op;
                    break;
                case '+': case '-':
                    n_val = evalPower(oldn2, n_val, oldop2);
                    oldop2 = 0;
                    n_val = evalProduct(oldn1, n_val, oldop1);
                    oldop1 = 0;
                    n_val = evalSum(oldn0, n_val, oldop0);
                    oldn0 = n_val;
                    oldop0 = op;
                    break;
                default:
                    break;
            }
        }
        return n_val;
    }

    mpz_class readNum(const std::string& str) {
        olds1 = s1;
        while (s1 < str.length() && std::isdigit(static_cast<unsigned char>(str[s1])))
            s1++;
        return mpz_class(str.substr(olds1, s1 - olds1));
    }

    mpz_class evalRand(char op, const mpz_class& oldn) {
        if (op == 'r' || op == 'R') {
            gmp_randstate_t state;
            gmp_randinit_default(state);
            uint64_t seed = static_cast<uint64_t>(std::chrono::steady_clock::now().time_since_epoch().count())
                          ^ (rng_counter.fetch_add(1, std::memory_order_relaxed) * 0x9e3779b97f4a7c15ULL);
            gmp_randseed_ui(state, static_cast<unsigned long>(seed));
            mpz_class res;
            mpz_urandomb(res.get_mpz_t(), state, oldn.get_ui());
            gmp_randclear(state);
            return res;
        }
        return oldn;
    }

    mpz_class evalFact(const mpz_class& oldn, char op) {
        mpz_class res = 1;
        if (op == '!') {
            for (mpz_class i = 1; i <= oldn; ++i)
                res *= i;
        } else if (op == '#') {
            for (mpz_class i = 1; i <= oldn; ++i) {
                bool prime = true;
                for (mpz_class j = 2; prime && (j * j <= i); ++j) {
                    if (i % j == 0)
                        prime = false;
                }
                if (prime)
                    res *= i;
            }
        } else {
            res = oldn;
        }
        return res;
    }

    mpz_class evalPower(const mpz_class& oldn, const mpz_class& n1, char op) {
        if (op == '^') {
            mpz_class res;
            mpz_pow_ui(res.get_mpz_t(), oldn.get_mpz_t(), n1.get_ui());
            return res;
        }
        return n1;
    }

    mpz_class evalProduct(const mpz_class& oldn, const mpz_class& n1, char op) {
        switch (op) {
            case '*': return oldn * n1;
            case '/': return oldn / n1;
            case '%': return oldn % n1;
            default:  return n1;
        }
    }

    mpz_class evalSum(const mpz_class& oldn, const mpz_class& n1, char op) {
        switch (op) {
            case '+': return oldn + n1;
            case '-': return oldn - n1;
            default:  return n1;
        }
    }

    bool isprime(const mpz_class& val) {
        if (mpz_sizeinbase(val.get_mpz_t(), 2) < 20)
            return brutep(val);
        else
            return fermat(val);
    }

    bool brutep(const mpz_class& val) {
        mpz_class a = 2;
        log_line([&](std::ostream& os) { os << "brutep:  "; });
        while (a * a <= val) {
            if (val % a == 0)
                return false;
            a++;
        }
        return true;
    }

    bool fermat(const mpz_class& val) {
        log_line([&](std::ostream& os) { os << "fermat:  "; });
        if (val < TWO) return false;
        if (val % TWO == 0) return false;

        mpz_class T = val;
        mpz_class a = 2;
        mpz_class modpow_res;

        while (a < HUNDRED && T == val) {
            mpz_powm(modpow_res.get_mpz_t(), a.get_mpz_t(), val.get_mpz_t(), val.get_mpz_t());
            mpz_class diff = modpow_res - a;
            T = gcd(val, diff);
            a++;
        }
        return !(T < val);
    }

    bool factorize(const mpz_class& val) {
        if (val <= ONE) return false;

        if (isprime(val)) {
            log_line([&](std::ostream& os) { os << val << "\n"; });
            return true;
        }

        mpz_class factor = ONE;

        log_line([&](std::ostream& os) { os << "\rwanless...          "; });
        factor = factorizewanless(val, THREE);

        if (factor <= ONE || factor >= val) {
            log_line([&](std::ostream& os) { os << "\rbrute...            "; });
            factor = factorizebrute(val);
        }
        if (factor <= ONE || factor >= val) {
            factor = factorizempqs(val);
        }
        if (factor <= ONE || factor >= val) {
            factor = factorizeecm(val);
        }
        if (factor <= ONE || factor >= val) {
            log_line([&](std::ostream& os) { os << "\rwanless...          "; });
            factor = factorizewanless(val, TENTHOUSAND);
        }
        if (factor <= ONE || factor >= val) {
            factor = factorizewe(val);
        }

        if (factor > ONE && factor < val) {
            log_line([&](std::ostream& os) { os << "\n"; });
            factorize(factor);
            factorize(val / factor);
            return true;
        }

        log_line([&](std::ostream& os) { os << "composite\t" << val << "\n"; });
        return false;
    }

    mpz_class factorizewanless(const mpz_class& val, const mpz_class& extent) {
        mpz_class T = 1;
        mpz_class a = 2;

        if (val < TWO) return ONE;
        if (val % TWO == 0) return TWO;

        mpz_class modpow_res;
        while (a * a <= val && (T == ONE || T == val) && a < extent) {
            mpz_powm(modpow_res.get_mpz_t(), a.get_mpz_t(), val.get_mpz_t(), val.get_mpz_t());
            T = gcd(val, modpow_res - a);
            a += TWO;
        }
        return T;
    }

    mpz_class factorizebrute(const mpz_class& val) {
        mpz_class a = 2;
        while (a < TENTHOUSAND && a * a <= val) {
            if (val % a == 0) return a;
            a++;
        }
        return val;
    }

    // Multi-threaded Wanless Extended routine
    mpz_class factorizewe(const mpz_class& val) {
        if (val < TWO) return ONE;
        if (val % TWO == 0) return TWO;

        mpz_class wanless = 2, nbits = 1;
        while (wanless < val) {
            wanless *= TWO;
            nbits++;
        }

        struct Candidate {
            uint64_t step;
            mpz_class prodA;
        };

        std::atomic<bool> found{false};
        std::atomic<uint64_t> next_step{1};
        std::atomic<uint64_t> max_reported_step{0};
        std::mutex factor_mtx;
        mpz_class found_factor = val;
        mpz_class found_prodA = 1;

        unsigned int workers = std::max(1u, num_threads);
        std::vector<std::thread> pool;
        pool.reserve(workers);

        // Sequential generator advances prodA cleanly without race conditions,
        // while worker threads compute b = prodA^wanless mod val and gcd(val, b^val - b).
        std::mutex gen_mtx;
        mpz_class cur_a = 2;
        mpz_class cur_prodA = 1;

        auto next_candidate = [&](Candidate& out) {
            std::lock_guard<std::mutex> lock(gen_mtx);
            for (mpz_class i = ONE; i <= nbits; i++) {
                cur_prodA *= cur_a;
                cur_prodA = modpos(cur_prodA, val);
                cur_a++;
            }
            out.step = next_step.fetch_add(1, std::memory_order_relaxed);
            out.prodA = cur_prodA;
        };

        for (unsigned int t = 0; t < workers; ++t) {
            pool.emplace_back([&]() {
                mpz_class b, modpow_res, T;
                while (!found.load(std::memory_order_acquire)) {
                    Candidate cand;
                    next_candidate(cand);

                    uint64_t prev_max = max_reported_step.load(std::memory_order_relaxed);
                    while (cand.step > prev_max &&
                           !max_reported_step.compare_exchange_weak(prev_max, cand.step, std::memory_order_relaxed)) {}

                    if ((cand.step % 4) == 0) {
                        log_line([&](std::ostream& os) {
                            os << "\rwanless ext...   base#" << max_reported_step.load(std::memory_order_relaxed) << "          ";
                        });
                    }

                    mpz_powm(b.get_mpz_t(), cand.prodA.get_mpz_t(), wanless.get_mpz_t(), val.get_mpz_t());
                    mpz_powm(modpow_res.get_mpz_t(), b.get_mpz_t(), val.get_mpz_t(), val.get_mpz_t());
                    T = gcd(val, modpow_res - b);

                    if (T > ONE && T < val) {
                        std::lock_guard<std::mutex> lock(factor_mtx);
                        if (!found.load(std::memory_order_relaxed)) {
                            found_factor = T;
                            found_prodA = cand.prodA;
                            found.store(true, std::memory_order_release);
                        }
                        break;
                    }
                }
            });
        }

        for (auto& th : pool) {
            th.join();
        }

        log_line([&](std::ostream& os) {
            os << "\t[prodA=" << found_prodA << "]";
        });
        return found_factor;
    }

    mpz_class rand2(std::mt19937_64& rng) {
        gmp_randstate_t state;
        gmp_randinit_default(state);
        uint64_t seed = rng() ^ static_cast<uint64_t>(std::chrono::steady_clock::now().time_since_epoch().count());
        gmp_randseed_ui(state, static_cast<unsigned long>(seed));
        mpz_class res;
        mpz_urandomb(res.get_mpz_t(), state, 50);
        gmp_randclear(state);
        return res;
    }

    mpz_class nextp(const mpz_class& val) {
        mpz_class p = val;
        do {
            p += ONE;
        } while (mpz_probab_prime_p(p.get_mpz_t(), 10) == 0);
        return p;
    }

    mpz_class inverse(const mpz_class& a, const mpz_class& b) {
        mpz_class res;
        if (mpz_invert(res.get_mpz_t(), a.get_mpz_t(), b.get_mpz_t()) == 0) {
            return 0;
        }
        return res;
    }

    mpz_class modpos(const mpz_class& a, const mpz_class& b) {
        mpz_class res = a % b;
        if (res < 0) res += b;
        return res;
    }

    int addition_1(const mpz_class& val, const Point& P1, const Point& P2, Point& P3) {
        mpz_class delta_x = modpos(P2.x - P1.x, val);
        mpz_class delta_y = modpos(P2.y - P1.y, val);

        if (P1.x == P2.x && (P1.y + P2.y == 0 || P1.y + P2.y == val || P1.y + P2.y == val * TWO)) {
            P3.x = ZERO;
            P3.y = ONE;
            return 1;
        }

        mpz_class inv_dx = inverse(delta_x, val);
        if (inv_dx == 0) {
            P3.x = ZERO;
            P3.y = ONE;
            return 1;
        }

        mpz_class m = modpos(delta_y * inv_dx, val);
        P3.x = modpos(m * m - (P1.x + P2.x), val);
        P3.y = modpos(m * (P1.x - P3.x) - P1.y, val);
        return 0;
    }

    void addition_2(const mpz_class& a, const mpz_class& val, const Point& P1, Point& P3) {
        mpz_class inv_2y = inverse(TWO * P1.y, val);
        if (inv_2y == 0) {
            P3.x = ZERO;
            P3.y = ONE;
            return;
        }
        mpz_class m = modpos((THREE * P1.x * P1.x + a) * inv_2y, val);
        P3.x = modpos(m * m - TWO * P1.x, val);
        P3.y = modpos(m * (P1.x - P3.x) - P1.y, val);
    }

    // Thread-local `d` avoids shared-state data races across ECM curves
    int multiply(const mpz_class& a, const mpz_class& q1, const mpz_class& val,
                 const Point& P, Point& R, mpz_class& d_out) {
        int value = 1;
        mpz_class k = q1;
        Point A(P.x, P.y), B(ZERO, ONE), C(ZERO, ZERO);

        while (value != 0 && k > ZERO) {
            if (k % TWO != ZERO) {
                d_out = gcd(modpos(B.x - A.x, val), val);
                k -= ONE;
                value = (d_out == ONE || d_out == val) ? 1 : 0;

                if (A.x == ZERO && A.y == ONE) {
                    // identity
                } else if (B.x == ZERO && B.y == ONE) {
                    B.x = A.x;
                    B.y = A.y;
                } else if (value == 1) {
                    addition_1(val, A, B, C);
                    B.x = C.x;
                    B.y = C.y;
                }
            } else {
                d_out = gcd(modpos(TWO * A.y, val), val);
                k >>= 1;
                value = (d_out == ONE || d_out == val) ? 1 : 0;

                if (value == 1) {
                    addition_2(a, val, A, C);
                    A.x = C.x;
                    A.y = C.y;
                }
            }
        }
        R.x = modpos(B.x, val);
        R.y = modpos(B.y, val);

        if (R.x == ZERO && R.y == ONE) return -1;
        return (value == 1) ? 0 : 1;
    }

    // Multi-threaded Elliptic Curve Method across stages B = 1000 .. 10^9
    mpz_class factorizeecm(const mpz_class& val) {
        if (val % TWO == 0) return TWO;
        if (val % THREE == 0) return THREE;
        if (val == ONE) return ONE;

        std::atomic<bool> found{false};
        std::mutex res_mtx;
        mpz_class result_g = val;

        unsigned int workers = std::max(1u, num_threads);

        for (mpz_class B = THOUSAND; B <= BILLION && !found.load(std::memory_order_acquire); B *= TEN) {
            std::atomic<long> curves_launched{0};
            const long max_curves = 50;
            std::vector<std::thread> pool;
            pool.reserve(workers);

            for (unsigned int t = 0; t < workers; ++t) {
                pool.emplace_back([&, B, t]() {
                    std::mt19937_64 rng(
                        static_cast<uint64_t>(std::chrono::steady_clock::now().time_since_epoch().count())
                        + (t + 1) * 0x517cc1b727220a95ULL
                        + rng_counter.fetch_add(1, std::memory_order_relaxed)
                    );

                    while (!found.load(std::memory_order_acquire)) {
                        long c_idx = curves_launched.fetch_add(1, std::memory_order_relaxed);
                        if (c_idx >= max_curves) break;

                        mpz_class a = rand2(rng);
                        Point X(ZERO, ONE), Y(ZERO, ZERO);
                        mpz_class d_local = ONE;
                        int step_status = 0;

                        log_line([&](std::ostream& os) {
                            os << "\recm...   B=" << B << ", curve#" << (c_idx + 1) << ", a=" << a << "          ";
                        });

                        mpz_class newq = TWO;
                        while (newq < B && step_status != 1 && !found.load(std::memory_order_acquire)) {
                            mpz_class q = newq;
                            mpz_class q1 = q;
                            mpz_class l = B / q;
                            while (q1 <= l) q1 *= q;

                            step_status = multiply(a, q1, val, X, Y, d_local);
                            X.x = Y.x;
                            X.y = Y.y;
                            newq = nextp(q);
                        }

                        mpz_class g = gcd(d_local, val);
                        if (g > ONE && g < val) {
                            std::lock_guard<std::mutex> lock(res_mtx);
                            if (!found.load(std::memory_order_relaxed)) {
                                result_g = g;
                                found.store(true, std::memory_order_release);
                            }
                            break;
                        }
                    }
                });
            }

            for (auto& th : pool) {
                th.join();
            }
        }

        return result_g;
    }

    int legendre(const mpz_class& val, const mpz_class& p) {
        mpz_class a = val % p;
        mpz_class m = p;
        int t = 1;

        while (a != 0) {
            mpz_class k = m % 8;
            bool zyva = (k == 3 || k == 5);

            while ((a % 2) == 0) {
                a /= TWO;
                if (zyva) t = -t;
            }
            mpz_class swap = a; a = m; m = swap;
            mpz_class x = a % 4, y = m % 4;
            if (x == 3 && x == y) t = -t;
            a %= m;
        }
        return (m == 1) ? t : 0;
    }

    mpz_class sqrtMod(const mpz_class& val, const mpz_class& p, std::mt19937_64& rng) {
        mpz_class a = val % p;
        if (p % 4 == 3) {
            mpz_class res;
            mpz_class exp = (p + 1) >> 2;
            mpz_powm(res.get_mpz_t(), a.get_mpz_t(), exp.get_mpz_t(), p.get_mpz_t());
            return res;
        } else {
            int d_val;
            do {
                d_val = 2 + static_cast<int>(rng() % 1000);
            } while (legendre(mpz_class(d_val), p) == 1);

            int s = 0;
            mpz_class t = p - 1;
            while (t % 2 == 0) {
                s++;
                t >>= 1;
            }

            mpz_class A, D;
            mpz_powm(A.get_mpz_t(), a.get_mpz_t(), t.get_mpz_t(), p.get_mpz_t());
            mpz_class d_mpz = d_val;
            mpz_powm(D.get_mpz_t(), d_mpz.get_mpz_t(), t.get_mpz_t(), p.get_mpz_t());

            int m = 0;
            mpz_class ADpowM = A;
            int twoPowI = 1;
            mpz_class D2 = D;

            for (int exp = 1 << (s - 1); exp != 0; exp >>= 1, twoPowI <<= 1, D2 = (D2 * D2) % p) {
                mpz_class check;
                mpz_class exp_mpz = exp;
                mpz_powm(check.get_mpz_t(), ADpowM.get_mpz_t(), exp_mpz.get_mpz_t(), p.get_mpz_t());
                if (check == (p - 1)) {
                    m += twoPowI;
                    ADpowM = (ADpowM * D2) % p;
                }
            }
            mpz_class res1, res2;
            mpz_class exp1 = (t + 1) >> 1;
            mpz_class exp2 = m >> 1;
            mpz_powm(res1.get_mpz_t(), a.get_mpz_t(), exp1.get_mpz_t(), p.get_mpz_t());
            mpz_powm(res2.get_mpz_t(), D.get_mpz_t(), exp2.get_mpz_t(), p.get_mpz_t());
            return (res1 * res2) % p;
        }
    }

    uint8_t log2_custom(int val) {
        int k = val;
        uint8_t log = 1;
        while (k != 1) {
            k >>= 1;
            log++;
        }
        return log;
    }

    bool prima(int i) {
        if (i == 2 || i == 3 || i == 5) return true;
        int rac = static_cast<int>(std::sqrt(i)) + 1;
        int k;
        for (k = 2; k != rac; k++)
            if (i % k == 0) break;
        return (k == rac);
    }

    mpz_class BigI(int i) {
        return mpz_class(i);
    }

    mpz_class Pow(const mpz_class& base_val, int k) {
        if (k == 0) return BigI(1);
        mpz_class r = Pow(base_val, k / 2);
        r = r * r;
        return (k % 2 == 0) ? r : r * base_val;
    }

    // Multi-threaded MPQS: parallel polynomial sieving + smooth relation trial division
    mpz_class factorizempqs(mpz_class input_n) {
        const int taille = 300000;
        const double ln2 = std::log(2.0);
        const int sup = 30;
        const int min = 10;
        const int tailleM1 = taille - 1;
        const mpz_class un = 1;
        const mpz_class zero = 0;
        const int multiplier = 1;

        size_t bit_len = mpz_sizeinbase(input_n.get_mpz_t(), 2);
        if (bit_len < 100 || bit_len > 250)
            return input_n;

        input_n *= BigI(multiplier);
        double lnN = std::log(input_n.get_d());
        double temp = 4.0 * std::exp(std::sqrt(lnN * std::log(lnN) / 12.0));
        int base = static_cast<int>(temp * std::log(temp));

        mpz_class q_start = sqrt(sqrt(BigI(2) * input_n) / BigI(taille));
        mpz_class racine = sqrt(input_n) + un;

        int tailprem = 1;
        for (int i = 2; i <= base; i++)
            if (prima(i) && legendre(input_n, BigI(i)) == 1) tailprem++;

        std::vector<int> prem(tailprem + 1, 0);
        tailprem = 1;
        prem[0] = -1;
        for (int i = 2; i <= base; i++) {
            if (prima(i) && legendre(input_n, BigI(i)) == 1) {
                prem[tailprem] = i;
                tailprem++;
            }
        }

        const int li = tailprem + sup;
        const int col = tailprem;
        const int liM1 = li - 1;

        std::vector<mpz_class> tab(li);
        std::vector<mpz_class> tabQ(li);
        std::vector<std::vector<uint8_t>> matrexp(li, std::vector<uint8_t>(col, 0));
        std::vector<std::vector<bool>> matr(li, std::vector<bool>(col, false));

        std::vector<mpz_class> tsqrt(col);
        std::vector<uint8_t> log2_vec(col);

        std::mt19937_64 master_rng(
            static_cast<uint64_t>(std::chrono::steady_clock::now().time_since_epoch().count())
            ^ rng_counter.fetch_add(1, std::memory_order_relaxed)
        );

        for (int i = min; i != tailprem; i++) {
            int premi = prem[i];
            tsqrt[i] = sqrtMod(input_n, BigI(premi), master_rng);
            log2_vec[i] = static_cast<uint8_t>(std::ceil(std::log(premi) / ln2));
        }

        // Pre-generate candidate primes q that are quadratic residues mod input_n
        // so worker threads can pull distinct polynomial indices lock-free.
        std::mutex q_gen_mtx;
        mpz_class cur_q = q_start;
        std::vector<mpz_class> q_pool;

        auto get_q_at = [&](size_t idx) -> mpz_class {
            std::lock_guard<std::mutex> lock(q_gen_mtx);
            while (q_pool.size() <= idx) {
                cur_q = nextp(cur_q);
                while (legendre(input_n, cur_q) != 1) {
                    cur_q = nextp(cur_q);
                }
                q_pool.push_back(cur_q);
            }
            return q_pool[idx];
        };

        std::atomic<size_t> next_poly_idx{0};
        std::atomic<int> nblisse_atomic{-1};
        std::atomic<int> nbfaux_atomic{0};
        std::mutex rel_mtx;

        mpz_class jgw_temp3 = racine * BigI(taille);
        uint8_t borne = static_cast<uint8_t>(mpz_sizeinbase(jgw_temp3.get_mpz_t(), 2) - log2_custom(base));

        unsigned int workers = std::max(1u, num_threads);
        std::vector<std::thread> pool;
        pool.reserve(workers);

        for (unsigned int t = 0; t < workers; ++t) {
            pool.emplace_back([&, t]() {
                std::mt19937_64 local_rng(
                    static_cast<uint64_t>(std::chrono::steady_clock::now().time_since_epoch().count())
                    + (t + 13) * 0x9e3779b97f4a7c15ULL
                );
                std::vector<uint8_t> w(taille, 0);

                while (nblisse_atomic.load(std::memory_order_acquire) < li - 1) {
                    size_t p_idx = next_poly_idx.fetch_add(1, std::memory_order_relaxed);
                    mpz_class q = get_q_at(p_idx);

                    mpz_class a, b0, h, inv_val, b1, b;
                    mpz_pow_ui(a.get_mpz_t(), q.get_mpz_t(), 2);
                    b0 = sqrtMod(input_n, q, local_rng);
                    h = (input_n - b0 * b0) / q;

                    inv_val = inverse(TWO * b0, q);
                    if (inv_val == 0) continue;

                    b1 = (h * inv_val) % q;
                    b = (b0 + b1 * q) % a;
                    if (b % TWO == 0) b = a - b;

                    std::fill(w.begin(), w.end(), 0);

                    for (int k = min; k != tailprem - 1; k++) {
                        int premi = prem[k];
                        uint8_t ajout = log2_vec[k];
                        mpz_class ainv = inverse(a, BigI(premi));
                        if (ainv == 0) continue;

                        mpz_class jgw_temp4 = ainv * (tsqrt[k] - b);
                        mpz_class jgw_temp5 = ainv * (-tsqrt[k] - b);
                        mpz_class jgw_temp6 = jgw_temp4 % BigI(premi);
                        mpz_class jgw_temp7 = jgw_temp5 % BigI(premi);

                        int j = static_cast<int>(jgw_temp6.get_si());
                        int j2 = static_cast<int>(jgw_temp7.get_si());
                        if (j < 0) j += premi;
                        if (j2 < 0) j2 += premi;

                        if (j < j2) {
                            int tmp = j2; j2 = j; j = tmp;
                        }
                        j2 = j - j2;
                        while (j < taille) {
                            w[j] = static_cast<uint8_t>(w[j] + ajout);
                            if (j - j2 >= 0) {
                                w[j - j2] = static_cast<uint8_t>(w[j - j2] + ajout);
                            }
                            j += premi;
                        }
                    }

                    for (int i = 0; i < taille; i++) {
                        if (nblisse_atomic.load(std::memory_order_acquire) >= li - 1) break;
                        while (i < tailleM1 && w[i] < borne) i++;
                        if (i >= taille) break;
                        if (w[i] >= borne) {
                            mpz_class facto = (a * BigI(i)) + b;
                            mpz_class ent = (facto * facto - input_n) / a;

                            std::vector<uint8_t> local_exp(col, 0);
                            std::vector<bool> local_row(col, false);

                            if (ent < zero) {
                                ent = -ent;
                                local_exp[0] = 1;
                                local_row[0] = true;
                            }

                            int j = 1;
                            uint8_t expo = 0;
                            mpz_class premj = BigI(2);
                            bool smooth = false;

                            while (true) {
                                if (ent % premj == zero) {
                                    ent /= premj;
                                    expo++;
                                    if (ent == un) {
                                        local_exp[j] = expo;
                                        if ((expo & 1) == 1) local_row[j] = true;
                                        smooth = true;
                                        break;
                                    }
                                } else {
                                    local_exp[j] = expo;
                                    if ((expo & 1) == 1) local_row[j] = true;
                                    expo = 0;
                                    j++;
                                    if (j == tailprem) {
                                        smooth = false;
                                        break;
                                    }
                                    premj = BigI(prem[j]);
                                }
                            }

                            if (!smooth) {
                                int bad = nbfaux_atomic.fetch_add(1, std::memory_order_relaxed) + 1;
                                if ((p_idx % 20) == 0) {
                                    int cur_smooth = std::max(0, nblisse_atomic.load(std::memory_order_relaxed));
                                    log_line([&](std::ostream& os) {
                                        os << "\rmpqs...   relations: " << cur_smooth << "(" << bad << ")="
                                           << (cur_smooth * 100) / (tailprem + sup) << "%          ";
                                    });
                                }
                                continue;
                            }

                            std::lock_guard<std::mutex> lock(rel_mtx);
                            int cur_nblisse = nblisse_atomic.load(std::memory_order_relaxed);
                            if (cur_nblisse < li - 1) {
                                cur_nblisse++;
                                tab[cur_nblisse] = facto;
                                tabQ[cur_nblisse] = q;
                                for (int c = 0; c < col; ++c) {
                                    matrexp[cur_nblisse][c] = local_exp[c];
                                    matr[cur_nblisse][c] = local_row[c];
                                }
                                nblisse_atomic.store(cur_nblisse, std::memory_order_release);

                                if (cur_nblisse % 10 == 0 || cur_nblisse == li - 1) {
                                    int bad = nbfaux_atomic.load(std::memory_order_relaxed);
                                    log_line([&](std::ostream& os) {
                                        os << "\rmpqs...   relations: " << cur_nblisse << "(" << bad << ")="
                                           << (cur_nblisse * 100) / (tailprem + sup) << "%          ";
                                    });
                                }
                            }
                        }
                    }
                }
            });
        }

        for (auto& th : pool) {
            th.join();
        }

        std::vector<std::vector<bool>> T(li, std::vector<bool>(li, false));
        std::vector<bool> bonPiv(li, true);

        for (int i = 0; i < li; i++) T[i][i] = true;
        log_line([&](std::ostream& os) { os << "Gauss"; });

        for (int m = 0; m < col; m++) {
            int piv = 0;
            while (true) {
                while (piv < li && !matr[piv][m]) piv++;
                if (piv >= li) { piv = -1; break; }
                if (bonPiv[piv]) break;
                piv++;
            }
            if (piv == -1) continue;
            bonPiv[piv] = false;
            int j2 = -1;
            while (true) {
                if (j2 == liM1) break;
                j2++;
                while (j2 < li && !matr[j2][m]) j2++;
                if (j2 >= li) break;
                if (j2 != piv) {
                    for (int bit = 0; bit < col; ++bit) matr[j2][bit] = matr[j2][bit] ^ matr[piv][bit];
                    for (int bit = 0; bit < li; ++bit) T[j2][bit] = T[j2][bit] ^ T[piv][bit];
                }
            }
        }

        mpz_class out = 1;
        std::vector<int> ligneExp(col, 0);
        for (int i = col; i < li; i++) {
            mpz_class prodQ = un;
            mpz_class ent = BigI(1);
            mpz_class inter = BigI(1);
            std::fill(ligneExp.begin(), ligneExp.end(), 0);

            for (int l = 0; l < li; l++) {
                if (T[i][l]) {
                    ent = (ent * tab[l]) % input_n;
                    for (int m = 0; m < col; m++) ligneExp[m] += matrexp[l][m];
                    prodQ = (prodQ * tabQ[l]) % input_n;
                }
            }
            // Handle sign factor at index 0 if odd
            if ((ligneExp[0] & 1) == 1) {
                inter = modpos(-inter, input_n);
            }
            for (int l = 1; l < col; l++) {
                inter = (inter * Pow(BigI(prem[l]), ligneExp[l] / 2)) % input_n;
            }

            mpz_class fact = gcd(input_n, ent - (inter * prodQ));
            if (fact != un && fact != input_n) {
                if (fact == BigI(multiplier)) continue;
                if ((input_n / fact) == BigI(multiplier)) continue;
                if (fact % BigI(multiplier) == zero) {
                    out = fact / BigI(multiplier);
                } else {
                    out = fact;
                }
                break;
            }
        }
        return out;
    }
};

int main() {
    Superfac323 superfac323inst;
    std::string sInput;

    if (std::getline(std::cin, sInput) && !sInput.empty()) {
        if (sInput[0] == 'f' || sInput[0] == 'F') {
            superfac323inst.s = sInput.substr(1);
            size_t first = superfac323inst.s.find_first_not_of(" \t\n\r");
            if (first != std::string::npos) superfac323inst.s = superfac323inst.s.substr(first);

            superfac323inst.s1 = 0;
            superfac323inst.olds1 = 0;
            superfac323inst.n = superfac323inst.eval(superfac323inst.s);

            std::cout << '[' << superfac323inst.n << "]\n";
        } else {
            superfac323inst.n = mpz_class(sInput);
        }

        auto starttime = std::chrono::high_resolution_clock::now();

        superfac323inst.factorize(superfac323inst.n);

        auto finishtime = std::chrono::high_resolution_clock::now();
        auto duration = std::chrono::duration_cast<std::chrono::seconds>(finishtime - starttime).count();

        std::cout << "duration: " << duration << " seconds\n\n";
    }
    return 0;
}
