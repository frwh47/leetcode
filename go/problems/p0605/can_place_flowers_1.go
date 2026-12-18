package p0605

type Solution1 struct{}

// 按左边界，右边界，中间三种情况分别判断，直接修改输入参数数组
// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (s *Solution1) canPlaceFlowers(flowerbed []int, n int) bool {
	size := len(flowerbed)
	for i := 0; i < size && n > 0; i++ {
		if flowerbed[i] == 1 {
			continue
		}

		if i == 0 {
			// 左边界
			// 到达右边界了 或者 右边有空地
			if i+1 == size || flowerbed[i+1] == 0 {
				flowerbed[i] = 1
				n--
			}
		} else if i+1 == size {
			// 右边界
			// 左边有空地
			if flowerbed[i-1] == 0 {
				flowerbed[i] = 1
				n--
			}
		} else {
			// 中间
			// 左边和右边都是空地
			if flowerbed[i-1] == 0 && flowerbed[i+1] == 0 {
				flowerbed[i] = 1
				n--
			}
		}
	}
	return n <= 0
}
