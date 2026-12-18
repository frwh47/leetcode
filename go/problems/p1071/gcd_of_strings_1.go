package p1071

type Solution1 struct{}

// 如果str1由x个t组成，str2由y个t组成，那么str1+str2==str2+str1
// t是公因子，t的最大长度就是gcd
// str1长度为N，str2长度为M
// 时间复杂度 O(N+M)
// 空间复杂度 O(N+M)
func (s *Solution1) gcdOfStrings(str1, str2 string) string {
	if str1+str2 != str2+str1 {
		return ""
	}
	g := gcd(len(str1), len(str2))
	return str1[:g]
}
