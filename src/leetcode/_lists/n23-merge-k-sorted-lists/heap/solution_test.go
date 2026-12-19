package heap

import (
	list "LeetCode-Go/collections"
	"LeetCode-Go/tst"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_mergeKLists(t *testing.T) {
	lists := []*list.ListNode{
		list.ArrayToList(tst.Str2List("[1,4,5]")),
		list.ArrayToList(tst.Str2List("[1,3,4]")),
		list.ArrayToList(tst.Str2List("[2,6]")),
	}
	assert.Equal(t, []int{1, 1, 2, 3, 4, 4, 5, 6}, list.ListToArray(mergeKLists(lists)))
}
