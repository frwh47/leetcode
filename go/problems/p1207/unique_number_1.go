package problems

type Solution1 struct{}

// 时间复杂度 O(N)
// 空间复杂度 O(N)
func (s *Solution1) uniqueOccurrences(arr []int) bool {
	numberFrequency := map[int]int{}
	for _, n := range arr {
		numberFrequency[n]++
	}

	occurrencies := map[int]struct{}{}
	for _, v := range numberFrequency {
		occurrencies[v] = struct{}{}
	}

	return len(numberFrequency) == len(occurrencies)
}
