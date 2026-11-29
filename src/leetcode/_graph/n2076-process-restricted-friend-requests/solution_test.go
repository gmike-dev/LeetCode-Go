package n2076_process_restricted_friend_requests

import (
	"LeetCode-Go/tst"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_friendRequests1(t *testing.T) {
	assert.Equal(t, []bool{true, false}, friendRequests(3, tst.Str2Matrix("[[0,1]]"), tst.Str2Matrix("[[0,2],[2,1]]")))
}

func Test_friendRequests2(t *testing.T) {
	assert.Equal(t, []bool{true, false}, friendRequests(3, tst.Str2Matrix("[[0,1]]"), tst.Str2Matrix("[[1,2],[0,2]]")))
}

func Test_friendRequests3(t *testing.T) {
	assert.Equal(t, []bool{true, false, true, false}, friendRequests(5, tst.Str2Matrix("[[0,1],[1,2],[2,3]]"), tst.Str2Matrix("[[0,4],[1,2],[3,1],[3,4]]")))
}
