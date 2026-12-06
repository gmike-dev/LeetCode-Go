package DfsSort

import (
	"LeetCode-Go/tst"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_sortItems(t *testing.T) {
	assert.Equal(t, "[7,0,5,2,6,3,4,1]", tst.List2Str(sortItems(8, 2, tst.Str2List("[-1,-1,1,0,0,1,0,-1]"), tst.Str2Matrix("[[],[6],[5],[6],[3,6],[],[],[]]"))))
	assert.Equal(t, "[]", tst.List2Str(sortItems(8, 2, tst.Str2List("[-1,-1,1,0,0,1,0,-1]"), tst.Str2Matrix("[[],[6],[5],[6],[3],[],[4],[]]"))))
}
