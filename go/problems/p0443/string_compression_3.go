package p0443

import (
	"strconv"
)

type Solution2 struct{}

func (s *Solution2) compress(chars []byte) int {
	length := len(chars)
	if length == 0 {
		return 0
	}
	pos := 0
	count := 0
	for i := 0; i < length; i++ {
		if chars[pos] == chars[i] {
			count++
		} else {
			if count > 1 {
				countString := strconv.Itoa(count)
				for j := 0; j < len(countString); j++ {
					pos++
					chars[pos] = countString[j]
				}
			}
			pos++
			chars[pos] = chars[i]
			count = 1
		}
	}
	if count > 1 {
		countString := strconv.Itoa(count)
		for j := 0; j < len(countString); j++ {
			pos++
			chars[pos] = countString[j]
		}
	}
	pos++
	return pos
}
