package p2215

type Solution1 struct{}

// nums1长度为M，nums2长度为N
// 时间复杂度 O(M+N)
// 空间复杂度 O(M+N)
func (s *Solution1) findDifference(nums1 []int, nums2 []int) [][]int {
	set1 := toSet(nums1)
	set2 := toSet(nums2)

	diff := [][]int{{}, {}}
	for k := range set1 {
		// 在set1中不在set2中
		if _, exist := set2[k]; !exist {
			diff[0] = append(diff[0], k)
		}
	}
	for k := range set2 {
		// 在set2中不在set1中
		if _, exist := set1[k]; !exist {
			diff[1] = append(diff[1], k)
		}
	}
	return diff
}

func toSet(nums []int) map[int]struct{} {
	// go里用value为struct{}的map来实现set
	set := map[int]struct{}{}
	for _, n := range nums {
		set[n] = struct{}{}
	}
	return set
}
