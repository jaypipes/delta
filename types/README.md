Package `types` contains functions for type inspection.

Subpackages `types/cast` and `types/convert` contain functions for type casting
and type conversion, respectively.

# Type definitions

A Go type definition gives an alternate name to some Go type. They are often
used for "enum"-like things.

```go
type StatusCode int

const (
    OK StatusCode = 200
    NotFound = 404
    Conflict = 409  
)
```

Above, the `StatusCode` type is a type definition over the built-in Go `int`
type.

<details open="true">
<summary>Use <code>IsTypeDef</code> to determine if something is a type definition.</summary>

```go
package main

import (
    "fmt"

    "github.com/jaypipes/delta/types"
)

type StatusCode int

const (
    OK StatusCode = 200
    NotFound = 404
    Conflict = 409  
)

func main() {
    x := int(200)
    code := OK

    fmt.Printf("is x a type def? %t\n", types.IsTypeDef(x))
    fmt.Printf("is code a type def? %t\n", types.IsTypeDef(code))
}
```

will output:

```
is x a type def? false
is code a type def? true
```

# Type inspection

`delta` groups data and variables into three main categories:

* **scalars** are things that represent a singular value.
* **slices** are things that contain zero or more values addressable via an
  integer index
* **records** are things that contain zero or more values addressable via a
  named key or field

> [!CAUTION]
> A `[]byte` or a type definition over `[]byte` is special, both in Go as well
> as the `delta` library.
>
> A `[]byte` is a `Slice` and it can be compared with another `Slice`
> containing `Scalar` things. A `[]byte` can also be compared directly with a
> `Scalar`. This follows Go's own internal rules that treat `string` and
> `[]byte` as comparable without any special conversion.

<details open="true">
<summary>Use <code>IsScalar</code> to determine if something is a scalar.</summary>

This example code demonstrates what the `delta` library considers scalars.

```go
package main

import (
    "fmt"

    "github.com/jaypipes/delta/types"
)

type StatusCode int

const (
    OK StatusCode = 200
    NotFound = 404
    Conflict = 409  
)

func main() {
    x := int(200)
    code := OK
    b := []byte("foo")
    s := struct{
        A int
    }{
        A: 1,
    }
    ss := []string{
        "foo", "bar",
    }
    codes := []StatusCode{
        OK, NotFound,
    }
    m := map[string]string{
        "k": "v",
    }

    fmt.Printf("is an int a scalar? %t\n", types.IsScalar(x))
    fmt.Printf("is a type definition of an int a scalar? %t\n", types.IsScalar(code))
    fmt.Printf("is a byte array a scalar? %t\n", types.IsScalar(b))
    fmt.Printf("is a struct a scalar? %t\n", types.IsScalar(s))
    fmt.Printf("is a slice of string scalar? %t\n", types.IsScalar(ss))
    fmt.Printf("is a slice of type definitions of an int a scalar? %t\n", types.IsScalar(codes))
    fmt.Printf("is a map a scalar? %t\n", types.IsScalar(m))
}
```

will output:

```
is an int a scalar? true
is a type definition of an int a scalar? true
is a byte array a scalar? false
is a struct a scalar? false
is a slice of string scalar? false
is a slice of type definitions of an int a scalar? false
is a map a scalar? false
```

</details>

<details open="true">
<summary>Use <code>IsSlice</code> to determine if something is a slice.</summary>

This example code demonstrates what the `delta` library considers slices.

```go
package main

import (
    "fmt"

    "github.com/jaypipes/delta/types"
)

type StatusCode int

const (
    OK StatusCode = 200
    NotFound = 404
    Conflict = 409  
)

func main() {
    x := int(200)
    code := OK
    b := []byte("foo")
    s := struct{
        A int
    }{
        A: 1,
    }
    ss := []string{
        "foo", "bar",
    }
    codes := []StatusCode{
        OK, NotFound,
    }
    m := map[string]string{
        "k": "v",
    }

    fmt.Printf("is an int a slice? %t\n", types.IsSlice(x))
    fmt.Printf("is a type definition of an int a slice? %t\n", types.IsSlice(code))
    fmt.Printf("is a byte array a slice? %t\n", types.IsSlice(b))
    fmt.Printf("is a struct a slice? %t\n", types.IsSlice(s))
    fmt.Printf("is a slice of string scalar? %t\n", types.IsSlice(ss))
    fmt.Printf("is a slice of type definitions of an int a slice? %t\n", types.IsSlice(codes))
    fmt.Printf("is a map a slice? %t\n", types.IsSlice(m))
}
```

will output:

```
is an int a slice? false
is a type definition of an int a slice? false
is a byte array a slice? true
is a struct a slice? false
is a slice of string scalar? true
is a slice of type definitions of an int a slice? true
```

</details>

<details open="true">
<summary>Use <code>IsRecord</code> to determine if something is a record.</summary>

This example code demonstrates what the `delta` library considers records.

```go
package main

import (
    "fmt"

    "github.com/jaypipes/delta/types"
)

type StatusCode int

const (
    OK StatusCode = 200
    NotFound = 404
    Conflict = 409  
)

func main() {
    x := int(200)
    code := OK
    b := []byte("foo")
    s := struct{
        A int
    }{
        A: 1,
    }
    ss := []string{
        "foo", "bar",
    }
    codes := []StatusCode{
        OK, NotFound,
    }
    m := map[string]string{
        "k": "v",
    }

    fmt.Printf("is an int a record? %t\n", types.IsRecord(x))
    fmt.Printf("is a type definition of an int a record? %t\n", types.IsRecord(code))
    fmt.Printf("is a byte array a record? %t\n", types.IsRecord(b))
    fmt.Printf("is a struct a record? %t\n", types.IsRecord(s))
    fmt.Printf("is a slice of string a record? %t\n", types.IsRecord(ss))
    fmt.Printf("is a slice of type definitions of an int a record? %t\n", types.IsRecord(codes))
    fmt.Printf("is a map a record? %t\n", types.IsRecord(m))
}
```

will output:

```
is an int a record? false
is a type definition of an int a record? false
is a byte array a record? false
is a struct a record? true
is a slice of string a record? false
is a slice of type definitions of an int a record? false
is a map a record? true
```

</details>
