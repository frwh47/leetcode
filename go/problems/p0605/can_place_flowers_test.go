package p0605

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCanPlaceFlowers_true1(t *testing.T) {
	for _, s := range solutions() {
		flowerbed := []int{0}
		n := 1
		assert.True(t, s.canPlaceFlowers(flowerbed, n))

		flowerbed = []int{0, 0}
		n = 1
		assert.True(t, s.canPlaceFlowers(flowerbed, n))

		flowerbed = []int{0, 0, 0}
		n = 2
		assert.True(t, s.canPlaceFlowers(flowerbed, n))

		flowerbed = []int{1, 0, 0}
		n = 1
		assert.True(t, s.canPlaceFlowers(flowerbed, n))

		flowerbed = []int{0, 0, 1}
		n = 1
		assert.True(t, s.canPlaceFlowers(flowerbed, n))
	}
}

func TestCanPlaceFlowers_true2(t *testing.T) {
	for _, s := range solutions() {
		flowerbed := []int{1, 0, 0, 0, 1}
		n := 1
		assert.True(t, s.canPlaceFlowers(flowerbed, n))

		flowerbed = []int{0, 0, 0, 0, 0}
		n = 3
		assert.True(t, s.canPlaceFlowers(flowerbed, n))

		flowerbed = []int{0, 0, 0, 1, 0, 0, 0}
		n = 2
		assert.True(t, s.canPlaceFlowers(flowerbed, n))
	}
}

func TestCanPlaceFlowers_false1(t *testing.T) {
	for _, s := range solutions() {
		flowerbed := []int{0}
		n := 2
		assert.False(t, s.canPlaceFlowers(flowerbed, n))

		flowerbed = []int{0, 0}
		n = 2
		assert.False(t, s.canPlaceFlowers(flowerbed, n))

		flowerbed = []int{0, 0, 0}
		n = 3
		assert.False(t, s.canPlaceFlowers(flowerbed, n))

		flowerbed = []int{1, 0, 0}
		n = 2
		assert.False(t, s.canPlaceFlowers(flowerbed, n))

		flowerbed = []int{0, 0, 1}
		n = 2
		assert.False(t, s.canPlaceFlowers(flowerbed, n))

		flowerbed = []int{0, 1, 0}
		n = 1
		assert.False(t, s.canPlaceFlowers(flowerbed, n))
	}
}

func TestCanPlaceFlowers_false2(t *testing.T) {
	for _, s := range solutions() {
		flowerbed := []int{1, 0, 0, 0, 1}
		n := 2
		assert.False(t, s.canPlaceFlowers(flowerbed, n))

		flowerbed = []int{1, 0, 0, 0, 0, 1, 0}
		n = 2
		assert.False(t, s.canPlaceFlowers(flowerbed, n))

		flowerbed = []int{0, 0, 0, 1, 0, 0, 0}
		n = 3
		assert.False(t, s.canPlaceFlowers(flowerbed, n))
	}
}

func solutions() []canPlaceFlowers {
	return []canPlaceFlowers{
		&Solution1{}, &Solution2{}, &Solution3{},
	}
}
