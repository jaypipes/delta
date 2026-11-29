Package `cmp` contains functions for determining if two things are comparable,
and comparing those things for equality and sorting.

* [Comparable](#comparable)
* [Equal](#equal)
* [EqualComparable](#equal-comparable)
* [Compare](#compare)

# Comparable

Use `Comparable` to determine if two subjects are comparable to each other.

Returns `true` if  subjects `a` and `b` are comparable to each other given any
specified [options](#compare-options).

> [!NOTE]
> `Comparable` is transitive: if `a` is comparable to `b`, then `b` must be
> compraable to `a`.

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
