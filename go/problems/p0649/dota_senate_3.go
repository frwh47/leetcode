package p0649

type Solution3 struct{}

// 时间复杂度 O(N*N)
// 空间复杂度 O(N)  senate转为切片
func (s *Solution3) predictPartyVictory(senate string) string {
	n := len(senate)
	if n < 1 {
		return ""
	}
	table := []byte(senate)

	rCount, dCount := 0, 0
	for _, ch := range table {
		if ch == 'R' {
			rCount++
		} else {
			dCount++
		}
	}

	pendingBanR, pendingBanD := 0, 0
	for rCount > 0 && dCount > 0 {
		for i := 0; i < n && rCount > 0 && dCount > 0; i++ {
			if table[i] == 'P' {
				continue
			}
			if table[i] == 'R' {
				if pendingBanR > 0 {
					pendingBanR--
					table[i] = 'P'
				} else {
					pendingBanD++
					dCount--
				}
			} else {
				if pendingBanD > 0 {
					pendingBanD--
					table[i] = 'P'
				} else {
					pendingBanR++
					rCount--
				}
			}
		}
	}

	if rCount > 0 {
		return "Radiant"
	}
	return "Dire"
}
