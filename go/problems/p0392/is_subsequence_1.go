package p0392

type Solution1 struct{}

// s的长度为M，t的长度为N
// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (so *Solution1) isSubsequence(s, t string) bool {
	ns, nt := len(s), len(t)
	if ns > nt {
		return false
	}

	is, it := 0, 0
	for is < ns && it < nt {
		if s[is] == t[it] {
			is++
			it++
		} else {
			it++
		}
	}
	return is == ns
}
