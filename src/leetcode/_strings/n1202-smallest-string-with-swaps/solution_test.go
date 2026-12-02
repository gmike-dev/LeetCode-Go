package n1202_smallest_string_with_swaps

import (
	"LeetCode-Go/tst"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_smallestStringWithSwaps(t *testing.T) {
	assert.Equal(t, "bacd", smallestStringWithSwaps("dcab", tst.Str2Matrix("[[0,3],[1,2]]")))
	assert.Equal(t, "abcd", smallestStringWithSwaps("dcab", tst.Str2Matrix("[[0,3],[1,2],[0,2]]")))
	assert.Equal(t, "abc", smallestStringWithSwaps("cba", tst.Str2Matrix("[[0,1],[1,2]]")))
	assert.Equal(t, "dqwyt", smallestStringWithSwaps("qdwyt", tst.Str2Matrix("[[2,3],[3,2],[0,1],[4,0],[3,2]]")))
}
