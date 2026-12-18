package p1071

import "sort"

type greatestCommonDivisorOfStrings interface {
	gcdOfStrings(str1, str2 string) string
}

// 辗转相除法 求最大公因子
func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func calcFactors(a int) []int {
	factors := []int{}
	for i := 1; i*i <= a; i++ {
		if a%i == 0 {
			factors = append(factors, i)
			if a/i != i {
				factors = append(factors, a/i)
			}
		}
	}
	sort.Ints(factors)
	return factors
}

func commonFactors(a, b int) []int {
	gcd := gcd(a, b)
	factors := calcFactors(gcd)
	return factors
}
