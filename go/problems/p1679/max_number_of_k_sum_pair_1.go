package p1679

type Solution1 struct{}

// a+b=k, 我们遇到a 在map里找有没有b，即k-a，找到就发现1对，map[k-a]-- 。
// 如果map里没找到k-a，那么把a存入map[a]++ ；后续遇到b，就在map里找 k-b，即a，map[a],找到就发现1对
// go 里对于map[int]int   v, ok := map[a] 如果map里没有a，那么v=0, ok=false 如果map里有a，那么 ok=true
// 时间复杂度 O(N)
// 空间复杂度 O(N)
func (s *Solution1) maxOperations(nums []int, k int) int {
	count := 0
	frequency := make(map[int]int)
	for _, n := range nums {
		if frequency[k-n] > 0 {
			count++
			frequency[k-n]--
		} else {
			frequency[n]++
		}
	}
	return count
}
