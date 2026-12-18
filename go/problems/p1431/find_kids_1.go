package p1431

type Solution1 struct{}

func (s *Solution1) kidsWithCandies(candies []int, extraCandies int) []bool {
	size := len(candies)
	if size == 0 {
		return []bool{}
	}
	maxNum := candies[0]
	for _, candy := range candies {
		maxNum = max(maxNum, candy)
	}
	answer := make([]bool, size)
	threshold := maxNum - extraCandies
	for i, candy := range candies {
		answer[i] = candy >= threshold
	}
	return answer
}
