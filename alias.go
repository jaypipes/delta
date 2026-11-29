package delta

import (
	"github.com/jaypipes/delta/cmp"
	"github.com/jaypipes/delta/diff"
	"github.com/jaypipes/delta/types"
)

var (
	IsScalar    = types.IsScalar
	IsSlice     = types.IsSlice
	IsPrimitive = types.IsPrimitive
	IsTypeDef   = types.IsTypeDef

	IsInteger      = types.IsInteger
	IsSignedIntger = types.IsSignedInteger

	IsFloat = types.IsFloat

	IsString    = types.IsString
	IsByteArray = types.IsByteArray
)

var (
	Comparable      = cmp.Comparable
	Compare         = cmp.Compare
	Equal           = cmp.Equal
	EqualComparable = cmp.EqualComparable
)

var (
	Diff = diff.Diff
)
