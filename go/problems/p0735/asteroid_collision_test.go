package p0735

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAsteroidCollision_1(t *testing.T) {
	for _, s := range solutions() {
		asteroids := []int{5, 10, -5}
		expected := []int{5, 10}
		actual := s.asteroidCollision(asteroids)
		msg := fmt.Sprintf("%s %T not equal\n%v != %v", t.Name(), s, expected, actual)
		assert.EqualValuesf(t, expected, actual, msg)

		asteroids = []int{8, -8}
		expected = []int{}
		actual = s.asteroidCollision(asteroids)
		msg = fmt.Sprintf("%s %T not equal\n%v != %v", t.Name(), s, expected, actual)
		assert.EqualValuesf(t, expected, actual, msg)

		asteroids = []int{-8, 8}
		expected = []int{-8, 8}
		actual = s.asteroidCollision(asteroids)
		msg = fmt.Sprintf("%s %T not equal\n%v != %v", t.Name(), s, expected, actual)
		assert.EqualValuesf(t, expected, actual, msg)

		asteroids = []int{10, 2, -5}
		expected = []int{10}
		actual = s.asteroidCollision(asteroids)
		msg = fmt.Sprintf("%s %T not equal\n%v != %v", t.Name(), s, expected, actual)
		assert.EqualValuesf(t, expected, actual, msg)

		asteroids = []int{3, 5, -6, 2, -1, 4}
		expected = []int{-6, 2, 4}
		actual = s.asteroidCollision(asteroids)
		msg = fmt.Sprintf("%s %T not equal\n%v != %v", t.Name(), s, expected, actual)
		assert.EqualValuesf(t, expected, actual, msg)

		asteroids = []int{-2, -1, 1, 2}
		expected = []int{-2, -1, 1, 2}
		actual = s.asteroidCollision(asteroids)
		msg = fmt.Sprintf("%s %T not equal\n%v != %v", t.Name(), s, expected, actual)
		assert.EqualValuesf(t, expected, actual, msg)
	}
}

func solutions() []asteroidCollision {
	return []asteroidCollision{
		&Solution1{}, &Solution2{},
	}
}
