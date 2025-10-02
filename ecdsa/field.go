package ecdsa

import "math/big"

func modAdd(a, b, p *big.Int) *big.Int {
	a = a.Mod(a, p)
	b = b.Mod(b, p)
	a = a.Add(a, b)
	return a.Mod(a, p)
}
func modSub(a, b, p *big.Int) *big.Int {
	zero := big.NewInt(0)
	b = b.Sub(zero, b)
	return modAdd(a, b, p)
}
func modMul(a, b, p *big.Int) *big.Int {
	a = a.Mod(a, p)
	b = b.Mod(b, p)
	a = a.Mul(a, b)
	return a.Mod(a, p)
}
func modInv(a, p *big.Int) *big.Int {
	return new(big.Int).ModInverse(a, p)
} // multiplicative inverse
//func modNeg(a, p *big.Int) *big.Int
//func modSqrt(a, p *big.Int) (*big.Int, bool) // optional
