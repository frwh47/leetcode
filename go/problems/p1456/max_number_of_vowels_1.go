package p1456

type Solution1 struct{}

// 先计算出前k个字母组成的窗口中含有多少个元音，
// 然后向右滑动窗口，添加右边的一个元素，减掉左边的一个元素，更新最大元音个数
// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (sol *Solution1) maxVowels(s string, k int) int {
	n := len(s)
	if k < 1 || k > n {
		return 0
	}
	count := 0
	for i := 0; i < k; i++ {
		if isVowel(s[i]) {
			count++
		}
	}

	maxCount := count
	for i := k; i < n; i++ {
		if isVowel(s[i]) {
			count++
		}
		if isVowel(s[i-k]) {
			count--
		}
		maxCount = max(maxCount, count)
	}
	return maxCount
}

func isVowel(ch byte) bool {
	switch ch {
	case 'a', 'e', 'i', 'o', 'u', 'A', 'E', 'I', 'O', 'U':
		return true
	}
	return false
}
