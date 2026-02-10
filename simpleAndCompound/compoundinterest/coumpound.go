package compoundinterest

import "math"
func CalculateCompoound(p,r float64,t,n int)float64{
	amount := p * math.Pow(1+r/float64(n), float64(n*t))
	return amount - p
}