package p0649

type Solution2 struct{}

// 最佳方案
// 时间复杂度 O(N)
// 空间复杂度 O(N) 两个队列
func (s *Solution2) predictPartyVictory(senate string) string {
	n := len(senate)
	if n == 0 {
		return ""
	}
	rQue := make([]int, 0, n)
	dQue := make([]int, 0, n)
	for i := 0; i < n; i++ {
		if senate[i] == 'R' {
			rQue = append(rQue, i)
		} else {
			dQue = append(dQue, i)
		}
	}
	for len(rQue) > 0 && len(dQue) > 0 {
		// 下标小的在前面，获胜，添加到末尾，并且+n以免和本轮混淆，准备下一轮
		if rQue[0] < dQue[0] {
			rQue = append(rQue, rQue[0]+n)
		} else {
			dQue = append(dQue, dQue[0]+n)
		}

		rQue = rQue[1:]
		dQue = dQue[1:]
	}

	if len(rQue) > 0 {
		return "Radiant"
	}
	return "Dire"
}
