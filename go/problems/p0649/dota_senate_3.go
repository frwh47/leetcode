package p0649

type Solution3 struct{}

// 时间复杂度 O(N*N)
// 空间复杂度 O(N)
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

	banR, banD := 0, 0
	for rCount > 0 && dCount > 0 {
		for i := 0; i < n && rCount > 0 && dCount > 0; i++ {
			if table[i] == 'P' {
				continue
			}
			if table[i] == 'R' {
				if banR > 0 {
					banR--
					table[i] = 'P'
				} else {
					banD++
					dCount--
				}
			} else {
				if banD > 0 {
					banD--
					table[i] = 'P'
				} else {
					banR++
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
