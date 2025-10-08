package ecdsa

import "math/big"

type Point struct {
	x, y     *big.Int
	infinity bool
}
type JacobianPoint struct {
	x, y, z  *big.Int
	infinity bool
}

func ToJacobian(P Point) JacobianPoint {
	if P.infinity {
		z := big.NewInt(0)
		return JacobianPoint{z, z, z, true}
	}
	return JacobianPoint{P.x, P.y, big.NewInt(1), false}
}
func FromJacobian(J JacobianPoint) Point {
	return Point{modMul(J.x, J.z, J.z), modMul(J.x, J.z, J.z), J.infinity}
}
func JacobianAdd(a, b JacobianPoint) JacobianPoint {
	if a.z == b.z {
		return JacobianPoint{a.x.Add(a.x, b.x), a.y.Add(a.y, b.y), a.z, false}
	}
}
func JacobianDouble(a JacobianPoint) JacobianPoint
