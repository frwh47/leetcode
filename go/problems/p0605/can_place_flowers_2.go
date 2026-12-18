package p0605

type Solution2 struct{}

// 按左边界，右边界，中间三种情况分别判断，记录左边一处的情况，不修改入参flowerbed
// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (s *Solution2) canPlaceFlowers(flowerbed []int, n int) bool {
	size := len(flowerbed)
	left := 0
	for i := 0; i < size && n > 0; i++ {
		if flowerbed[i] == 1 {
			left = 1
			continue
		}
		if i == 0 {
			// 左边界
			// 到达右边界了 或者 右边是空地
			if i+1 == size || flowerbed[i+1] == 0 {
				// 种花，left置为1，下次遇到就知道左边有花
				n--
				left = 1
			} else {
				left = 0
			}
		} else if i+1 == size {
			// 右边界
			// 左边是空地
			if left == 0 {
				n--
				left = 1
			} else {
				left = 0
			}
		} else {
			// 中间
			// 左边和右边都是空地
			if left == 0 && flowerbed[i+1] == 0 {
				n--
				left = 1
			} else {
				left = 0
			}
		}
	}
	return n <= 0
}
