package p0933

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_1(t *testing.T) {
	rc := RecentCounter{}
	assert.Equal(t, 1, rc.Ping(1))
	assert.Equal(t, 2, rc.Ping(100))
	assert.Equal(t, 3, rc.Ping(3001))
	assert.Equal(t, 3, rc.Ping(3002))
	assert.Equal(t, 3, rc.Ping(6000))
	assert.Equal(t, 2, rc.Ping(7000))
}
