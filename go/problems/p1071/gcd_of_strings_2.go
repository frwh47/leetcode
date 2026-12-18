package p1071

import "strings"

type Solution2 struct{}

// str1长度为N，str2长度为M
// 时间复杂度 O(N+M)
// 空间复杂度 O(gcd(N,M))
func (s *Solution2) gcdOfStrings(str1, str2 string) string {
	g := gcd(len(str1), len(str2))
	sub := str1[:g]

	if check2(str2, sub) && check(str1, sub) {
		return sub
	}
	return ""
}

func check(word, sub string) bool {
	lenWord := len(word)
	lenSub := len(sub)
	if lenSub <= 0 || lenWord < lenSub || lenWord%lenSub != 0 {
		return false
	}

	for i, j := 0, 0; i < lenWord; i++ {
		if j < lenSub {
			if word[i] != sub[j] {
				return false
			}
			j++
		} else {
			j = 0
			i--
		}
	}
	return true
}

// 使用Repeat方法 简化代码
func check2(word, sub string) bool {
	lenWord := len(word)
	lenSub := len(sub)
	if lenSub <= 0 || lenWord < lenSub || lenWord%lenSub != 0 {
		return false
	}

	return word == strings.Repeat(sub, lenWord/lenSub)
}
