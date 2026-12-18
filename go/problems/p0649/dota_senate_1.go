package p0649

type Solution1 struct{}

// 时间复杂度 O(N*N)  删除对手时会移动元素，导致O(N*N)
// 空间复杂度 O(N)
func (s *Solution1) predictPartyVictory(senate string) string {
	if len(senate) < 1 {
		return ""
	}
	queue := []byte(senate)

	for len(queue) > 1 {
		p1 := queue[0]

		// 找第一个对手
		qn := len(queue)
		i := 1
		for ; i < qn; i++ {
			if p1 != queue[i] {
				break
			}
		}
		if i >= qn-1 {
			// 对手在末位 或者没有对手，不需要再循环了，可以获知p1方获胜
			break
		}
		// 去掉对手，把p1移到最后
		queue = append(queue[:i], queue[i+1:]...)
		queue = append(queue[1:], p1)
	}

	if queue[0] == 'R' {
		return "Radiant"
	}
	return "Dire"
}
