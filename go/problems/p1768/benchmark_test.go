package p1768

import (
	"strings"
	"testing"
)

// 版本 A：下标赋值，长度精确
func mergeIndex(r1, r2 []rune) string {
	len1, len2 := len(r1), len(r2)
	word := make([]rune, len1+len2)
	k := 0
	for i := 0; i < len1 || i < len2; i++ {
		if i < len1 {
			word[k] = r1[i]
			k++
		}
		if i < len2 {
			word[k] = r2[i]
			k++
		}
	}
	return string(word)
}

// 版本 B：append + 预分配容量
func mergeAppend(r1, r2 []rune) string {
	len1, len2 := len(r1), len(r2)
	word := make([]rune, 0, len1+len2)
	for i := 0; i < len1 || i < len2; i++ {
		if i < len1 {
			word = append(word, r1[i])
		}
		if i < len2 {
			word = append(word, r2[i])
		}
	}
	return string(word)
}

// 版本 C：strings.Builder（rune 版）
func mergeBuilder(r1, r2 []rune) string {
	len1, len2 := len(r1), len(r2)
	var b strings.Builder
	b.Grow(len1*3 + len2*3) // 粗估，见下文说明
	for i := 0; i < len1 || i < len2; i++ {
		if i < len1 {
			b.WriteRune(r1[i])
		}
		if i < len2 {
			b.WriteRune(r2[i])
		}
	}
	return b.String()
}

var (
	short1 = []rune(strings.Repeat("a", 50))
	short2 = []rune(strings.Repeat("b", 50))
	long1  = []rune(strings.Repeat("a", 50000))
	long2  = []rune(strings.Repeat("b", 50000))
)

func BenchmarkIndex_100(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = mergeIndex(short1, short2)
	}
}

func BenchmarkAppend_100(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = mergeAppend(short1, short2)
	}
}

func BenchmarkBuilder_100(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = mergeBuilder(short1, short2)
	}
}

func BenchmarkIndex_100k(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = mergeIndex(long1, long2)
	}
}

func BenchmarkAppend_100k(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = mergeAppend(long1, long2)
	}
}

func BenchmarkBuilder_100k(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = mergeBuilder(long1, long2)
	}
}
