package n1201_ugly_number_iii

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_nthUglyNumber(t *testing.T) {
	assert.Equal(t, 4, nthUglyNumber(3, 2, 3, 5))
	assert.Equal(t, 6, nthUglyNumber(4, 2, 3, 4))
	assert.Equal(t, 10, nthUglyNumber(5, 2, 11, 13))
	assert.Equal(t, 8, nthUglyNumber(5, 2, 3, 3))
}
