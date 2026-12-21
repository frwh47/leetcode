package p0649

import "container/list"

type Solution5 struct{}

// 用list双链表 模拟投票
// 时间复杂度 O(N*N)
// 空间复杂度 O(N)
func (so *Solution5) predictPartyVictory(senate string) string {
	queue := list.New()

	n := len(senate)
	rCount, dCount := 0, 0
	for i := 0; i < n; i++ {
		if senate[i] == 'R' {
			rCount++
		} else {
			dCount++
		}
		queue.PushBack(senate[i])
	}

	for rCount > 0 && dCount > 0 {
		cur := queue.Front()
		for p := cur.Next(); p != nil; {
			if p.Value == cur.Value {
				p = p.Next()
			} else {
				if p.Value.(byte) == 'R' {
					rCount--
				} else {
					dCount--
				}
				// 禁止对手，删除
				queue.Remove(p)

				// 把cur从首端移到末端
				// 从首端摘下
				queue.Remove(cur)
				// 加到末端
				queue.PushBack(cur.Value)
				break
			}
		}
	}

	if rCount > 0 {
		return "Radiant"
	}
	if dCount > 0 {
		return "Dire"
	}
	return ""
}
