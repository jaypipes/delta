Package `cmp` contains functions for efficiently determining if two things are
comparable, and comparing those things for equality and sorting.

* [Comparable](#comparable)
* [Equal](#equal)
* [EqualComparable](#equal-comparable)
* [Compare](#compare)

# Comparable

Use `Comparable` to determine if two subjects are comparable to each other.

Returns `true` if  subjects `a` and `b` are comparable to each other given any
specified [`Option`s](#compare-options).

> [!NOTE]
> `Comparable` is transitive: if `a` is comparable to `b`, then `b` must be
> comparable to `a`.

When determining comparability between subjects, `Comparable` uses the
following heuristics.

Subjects that are type definitions over Go primitives are first resolved to
their underlying primitives unless `NoResolveTypeDef` is passed.

The type category of the subjects -- scalar, slice or record -- must be the
same, with one exception: a `[]byte` is a slice but can be compared to a
subject that is either a scalar or a slice.

When passing `NoCast`, the Go type primitive of the compared subjects must
be identical, with one exception: a `[]byte` is always comparable to a
`string`. For integer primitives, the size and sign must be identical. For
float primitives, the size must be identical.

When passing `NoConvert`, the Go type primitive of the compared subjects
must be up-castable. Go type primitives are up-castable in the following
cases:

- Integer primitives being compared to other integer primitives are first
type-cast to the largest size of the underlying signed or unsigned
integer primitive.
- Float primitives being compared to other float primitives are first
type-cast to float64.
- If one of the subjects is `string` and the other is `[]byte`, the
`[]byte` is type-cast to `string`.
- Integer primitives being compared to float primitives are first type-cast
to the largest size of the underlying signed or unsigned integer
primitive.

When neither `NoCast` nor `NoConvert` is passed, the Go type primitive of
the compared subjects must be convertible. All cases handled by `NoCast` are
also handled by `NoConvert`. In addition, Go type primitives are convertible
in the following cases, all of which are transitive:

- Integer primitives are convertible to float, string, []byte and bool
primitives.
- Float primitives are convertible to integer, string and []byte primitives.
- Float primitives are not convertible to bool primitives.

## Compare options

All functions in the `cmp` package accept zero or more `Option`s that influence
how the subjects are compared.

To disable the automatic resolution of Go type definitions to their underlying
Go type primitives, pass `NoResolveTypeDef`.

To disable the default behaviour of "up-casting" all integer and float Go types
to their largest size before comparing values, pass `NoCast`.

To disable the default behaviour of comparing string, integer, float and bool
primitives to each other via type conversion rules, pass `NoConvert`.

# Equal

Use `Equal` to determine if two subjects are equal to each other.

Returns `true` if subjects `a` and `b` are equal to each other given any
specified [options](#compare-options).

> [!NOTE]
> Equal treats `nil` values specially.
> 
> If both `a` and `b` are `nil`, `Equal` returns `true`.
> If either `a` or `b` is `nil`, `Equal` returns `false`.

> [!CAUTION]
> `Equal` returns `false` if the subjects are not comparable.
> 
> Use [`Comparable`](#comparable) to test whether two subjects can be compared.
>
> Use [`EqualComparable`](#equalcomparable) to test whether two subjects can be
> compared and whether they are equal.

> [!NOTE]
> `Equal` is transitive: if `a` is equal to `b`, then `b` must be
> equal to `a`.

# EqualComparable

Use `EqualComparable` to simulataneously determine if two subjects are
comparable and equal to each other.

Returns two bools. The first bool is `true` if subjects `a` and `b` are equal
to each other given any specified [options](#compare-options). The second bool
is `true` if subjects `a` and `b` are comparable to each other given those same
options.

# Examples

The following examples demonstrate how to use `cmp`'s functions with a variety
of input data.

<details>
<summary>Comparing integer types</summary>

```go
package main

import (
    "fmt"

    "github.com/jaypipes/delta"
)

type MyIntType int

const (
    MyIntTypeZero MyIntType = 0
)

func main() {
    a := int(0)
    subjects := []any{
        int(0),
        uint(0),
        float32(0.0),
        int8(0),
        MyIntTypeZero,
    }

    for _, b := range subjects {
        got := delta.StrictEqual(a, b)
        fmt.Printf(
            "is %v (%T) strictly equal to %v (%T)? %t\n",
            a, a, b, b, got,
        )
    }

    mt1 := MyIntTypeZero
    mt2 := MyIntTypeZero

    got := delta.StrictEqual(mt1, mt2)
    fmt.Printf(
        "is %v (%T) strictly equal to %v (%T)? %t\n",
        mt1, mt1, mt2, mt2, got,
    )
}
```

will output:

```
is 0 (int) strictly equal to 0 (int)? true
is 0 (int) strictly equal to 0 (uint)? false
is 0 (int) strictly equal to 0 (float32)? false
is 0 (int) strictly equal to 0 (int8)? false
is 0 (int) strictly equal to 0 (MyIntType)? false
is 0 (MyIntType) strictly equal to 0 (MyIntType)? true
```
</details>
