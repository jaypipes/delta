Package `types` contains functions for type inspection.

Subpackages `types/cast` and `types/convert` contain functions for type casting
and type conversion, respectively.

# Category

`delta` groups data and variables into three main categories:

* `Scalar` is for things that represent a singular value
* `Slice` is for things contain zero or more values addressable via an
  integer index
* `Record` is for things that contain zero or more values addressable via a
  named key or field

> [!CAUTION]
> A `[]byte` or a type definition over `[]byte` is special, both in Go as well
> as the `delta` library.
>
> A `[]byte` is a `Slice` and it can be compared with another `Slice`
> containing `Scalar` things. A `[]byte` can also be compared directly with a
> `Scalar`. This follows Go's own internal rules that treat `string` and
> `[]byte` as comparable without any special conversion.
