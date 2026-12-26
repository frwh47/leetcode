package p0399

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func solutions() []evaluateDivision {
	return []evaluateDivision{
		&Solution1{},
	}
}

func TestCalcEquation_1(t *testing.T) {
	for _, so := range solutions() {
		equations := [][]string{{"a", "b"}, {"b", "c"}}
		values := []float64{2.0, 3.0}
		queries := [][]string{{"a", "c"}, {"b", "a"}, {"a", "e"}, {"a", "a"}, {"x", "x"}}
		expected := []float64{6.00000, 0.50000, -1.00000, 1.00000, -1.00000}
		actual := so.calcEquation(equations, values, queries)
		assert.EqualValues(t, expected, actual)

		equations = [][]string{{"a", "b"}, {"b", "c"}, {"bc", "cd"}}
		values = []float64{1.5, 2.5, 5.0}
		queries = [][]string{{"a", "c"}, {"c", "b"}, {"bc", "cd"}, {"cd", "bc"}}
		expected = []float64{3.75000, 0.40000, 5.00000, 0.20000}
		actual = so.calcEquation(equations, values, queries)
		assert.EqualValues(t, expected, actual)

		equations = [][]string{{"a", "b"}}
		values = []float64{0.5}
		queries = [][]string{{"a", "b"}, {"b", "a"}, {"a", "c"}, {"x", "y"}}
		expected = []float64{0.50000, 2.00000, -1.00000, -1.00000}
		actual = so.calcEquation(equations, values, queries)
		assert.EqualValues(t, expected, actual)

		equations = [][]string{{"a", "b"}, {"b", "c"}, {"c", "d"}, {"d", "e"}}
		values = []float64{0.5, 0.2, 0.1, 2.0}
		queries = [][]string{{"a", "b"}, {"b", "a"}, {"a", "e"}, {"e", "a"}}
		expected = []float64{0.50000, 2.00000, 0.020, 50}
		actual = so.calcEquation(equations, values, queries)
		assert.InDeltaSlice(t, expected, actual, 1e-9)

		equations = [][]string{{"a", "b"}, {"b", "a"}, {"b", "c"}, {"c", "b"}, {"e", "c"}}
		values = []float64{0.5, 2.0, 0.1, 10, 0.25}
		queries = [][]string{{"a", "b"}, {"b", "a"}, {"a", "c"}, {"a", "e"}}
		expected = []float64{0.50000, 2.00000, 0.050, 0.200}
		actual = so.calcEquation(equations, values, queries)
		assert.InDeltaSlice(t, expected, actual, 1e-9)
	}
}

func TestCalcEquation_2(t *testing.T) {
	for _, so := range solutions() {
		equations := [][]string{{"a", "b"}}
		values := []float64{2.0}
		queries := [][]string{{"a", "b"}, {"b", "a"}, {"a", "a"}, {"b", "b"}, {"c", "c"}, {"a", "c"}}
		expected := []float64{2.0, 0.50, 1.0, 1.0, -1.0, -1.0}
		actual := so.calcEquation(equations, values, queries)
		assert.EqualValues(t, expected, actual)
	}
}
