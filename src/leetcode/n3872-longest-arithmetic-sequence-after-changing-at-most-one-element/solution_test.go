package n3872_longest_arithmetic_sequence_after_changing_at_most_one_element

import (
	"LeetCode-Go/tst"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_longestArithmetic1(t *testing.T) {
	assert.Equal(t, 5, longestArithmetic(tst.Str2List("[9,7,5,10,1]")))
}
func Test_longestArithmetic2(t *testing.T) {
	assert.Equal(t, 3, longestArithmetic(tst.Str2List("[1,2,6,7]")))
}
func Test_longestArithmetic3(t *testing.T) {
	assert.Equal(t, 4, longestArithmetic(tst.Str2List("[1,1,1,2]")))
}
func Test_longestArithmetic4(t *testing.T) {
	assert.Equal(t, 4, longestArithmetic(tst.Str2List("[1,1,2,3]")))
}
