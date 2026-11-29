package types_test

import (
	"fmt"
	"slices"
	"testing"

	testtypes "github.com/jaypipes/delta/internal/testing/types"
	"github.com/jaypipes/delta/types"
	"github.com/stretchr/testify/require"
)

func TestIsPrimitive(t *testing.T) {
	notPrims := slices.Concat(
		[]any{
			testtypes.NilInterface,
			testtypes.NotNilInterface,
			struct{ a string }{a: "1"},
			func() {},
			nil,
			map[string]string{"a": "a"},
			[]string{"a"},
		},
		// Type definitions over built-in primitives are not primitives.
		testtypes.PrimitiveTypeDefZeroValues,
	)
	t.Run("not primitives", func(t *testing.T) {
		require := require.New(t)
		for _, subject := range notPrims {
			require.False(
				types.IsPrimitive(subject),
				fmt.Sprintf(
					"expected %v (%T) not to be a primitive",
					subject, subject,
				),
			)
		}
	})

	t.Run("primitives", func(t *testing.T) {
		require := require.New(t)
		for _, subject := range testtypes.PrimitiveZeroValues {
			require.True(
				types.IsPrimitive(subject),
				fmt.Sprintf(
					"expected %v (%T) to be a primitive",
					subject, subject,
				),
			)
		}
	})
}
