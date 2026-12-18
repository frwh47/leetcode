package p0347

func (s *Solution3) topKFrequent(nums []int, k int) []int {
	freqMap := make([]int, len(nums)+1)
	for _, num := range nums {
		freqMap[num]++
	}

	buckets := make([][]int, len(freqMap)+1)
	for num, freq := range freqMap {
		buckets[freq] = append(buckets[freq], num)
	}

	ret := make([]int, 0)
	for i := len(buckets) - 1; i > 0 && len(ret) < k; i-- {
		ret = append(ret, buckets[i]...)
	}
	if len(ret) < k {
		return ret
	}
	return ret[:k]
}

type Solution3 struct {
}
