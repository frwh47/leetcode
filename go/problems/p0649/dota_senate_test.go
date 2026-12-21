package p0649

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_1(t *testing.T) {
	for _, s := range solutions() {
		senate := "RD"
		assert.Equal(t, "Radiant", s.predictPartyVictory(senate))

		senate = ""
		assert.Equal(t, "", s.predictPartyVictory(senate))

		senate = "RDD"
		assert.Equal(t, "Dire", s.predictPartyVictory(senate))

		senate = "RRRRDD"
		assert.Equal(t, "Radiant", s.predictPartyVictory(senate))

		senate = "DDRRR"
		assert.Equal(t, "Dire", s.predictPartyVictory(senate))
	}
}

func solutions() []dotaSenate {
	return []dotaSenate{
		&Solution1{}, &Solution2{}, &Solution3{}, &Solution4{}, &Solution5{},
	}
}
