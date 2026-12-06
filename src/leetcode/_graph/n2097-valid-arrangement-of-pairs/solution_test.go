package n2097_valid_arrangement_of_pairs

import (
	"LeetCode-Go/tst"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_validArrangement1(t *testing.T) {
	assert.Equal(t, "[[11,9],[9,4],[4,5],[5,1]]", tst.Mx2Str(validArrangement(tst.Str2Matrix("[[5,1],[4,5],[11,9],[9,4]]"))))
}

func Test_validArrangement2(t *testing.T) {
	assert.Equal(t, "[[1,3],[3,2],[2,1]]", tst.Mx2Str(validArrangement(tst.Str2Matrix("[[1,3],[3,2],[2,1]]"))))
}

func Test_validArrangement3(t *testing.T) {
	assert.Equal(t, "[[1,2],[2,1],[1,3]]", tst.Mx2Str(validArrangement(tst.Str2Matrix("[[1,2],[1,3],[2,1]]"))))
}

func Test_validArrangement4(t *testing.T) {
	assert.Equal(t, "[[8,5],[5,0],[0,8],[8,7],[7,0],[0,7],[7,8],[8,0],[0,5]]",
		tst.Mx2Str(validArrangement(tst.Str2Matrix("[[8,5],[8,7],[0,8],[0,5],[7,0],[5,0],[0,7],[8,0],[7,8]]"))))
}
