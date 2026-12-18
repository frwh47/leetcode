package p0443

import (
	"strconv"
)

type Solution1 struct{}

// 依次算出每个字母重复多少次，然后依次写入字母和次数
// 时间复杂度 O(N)
// 空间复杂度 O(1)
func (s *Solution1) compress(chars []byte) int {
	length := len(chars)
	writePos := 0
	for i := 0; i < length; {
		// 计算chars[i]字母重复多少次
		count := 0
		for j := i; j < length && chars[i] == chars[j]; j++ {
			count++
		}
		// 字母写入最终结果
		chars[writePos] = chars[i]
		writePos++
		// 次数大于1时写入重复次数
		if count > 1 {
			countString := strconv.Itoa(count)
			for k := 0; k < len(countString); k++ {
				chars[writePos] = countString[k]
				writePos++
			}
		}
		// 此字母处理完毕，准备下一个
		i += count
	}
	return writePos
}
