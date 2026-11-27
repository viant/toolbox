package toolbox_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/viant/toolbox"
)

func TestProcess2DSliceInBatchesBoundaries(t *testing.T) {
	for _, tc := range []struct {
		size int
		want []int
	}{
		{0, nil},
		{1, []int{1}},
		{199, []int{199}},
		{200, []int{200}},
		{201, []int{200, 1}},
		{400, []int{200, 200}},
		{401, []int{200, 200, 1}},
	} {
		t.Run(fmt.Sprint(tc.size), func(t *testing.T) {
			rows := make([][]interface{}, tc.size)
			for i := range rows {
				rows[i] = []interface{}{i + 1, i + 1000}
			}
			var sizes []int
			got := make([][]interface{}, 0, tc.size)
			toolbox.Process2DSliceInBatches(rows, 200, func(batch [][]interface{}) {
				sizes = append(sizes, len(batch))
				got = append(got, batch...)
			})
			require.Equal(t, rows, got, "all original identity tuples in original order")
			require.Equal(t, tc.want, sizes, "only nonempty verification batches")
		})
	}
}
