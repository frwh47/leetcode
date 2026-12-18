package p1456

type Solution3 struct{}

var vowelMap = map[byte]bool{
	'a': true, 'e': true, 'i': true, 'o': true, 'u': true,
	'A': true, 'E': true, 'I': true, 'O': true, 'U': true,
}

// 最慢
// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (sol *Solution3) maxVowels(s string, k int) int {
	n := len(s)
	if k < 1 || k > n {
		return 0
	}
	count := 0
	for i := 0; i < k; i++ {
		if vowelMap[s[i]] {
			count++
		}
	}

	maxCount := count
	for i := k; i < n; i++ {
		if vowelMap[s[i]] {
			count++
		}
		if vowelMap[s[i-k]] {
			count--
		}
		maxCount = max(maxCount, count)
	}
	return maxCount
}
