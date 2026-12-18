package p1456

type Solution2 struct{}

// 用查表代替方法判断是否是元音，用空间换时间，速度更快
var vowelTable = [256]bool{
	'a': true, 'e': true, 'i': true, 'o': true, 'u': true,
	'A': true, 'E': true, 'I': true, 'O': true, 'U': true,
}

// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (sol *Solution2) maxVowels(s string, k int) int {
	n := len(s)
	if k < 1 || k > n {
		return 0
	}
	count := 0
	for i := 0; i < k; i++ {
		if vowelTable[s[i]] {
			count++
		}
	}

	maxCount := count
	for i := k; i < n; i++ {
		if vowelTable[s[i]] {
			count++
		}
		if vowelTable[s[i-k]] {
			count--
		}
		maxCount = max(maxCount, count)
	}
	return maxCount
}
