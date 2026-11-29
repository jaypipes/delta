Package `diff` contains functions for collecting differences between two
things.

# Core concepts

## FieldPath

`FieldPath` represents a "route" to an individual field within a
(`types.Record`) subject being compared.

For example, given the following struct type definitions:

```go
type Deployment struct {
    Spec DeploymentSpec
    Status DeploymentStatus
}

type DeploymentSpec struct {
    Replicas int
    Labels map[string]string
}

type DeploymentStatus struct {
    ReadyReplicas int
}
```

A `FieldPath` of `spec.labels.application` would select the `application` key
in the `Deployment` struct subject's `Spec` field's `Labels` map field.

A `FieldPath` of `status.readyReplicas` would select the `readyReplicas` field
in the `Deployment` struct subject's `Status` field.

> ![NOTE]
> Use `fieldpath.FromString` to construct a `FieldPath` from a string
> containing a dot-separated field identifier.

## Difference

`Difference` is a struct that represents the difference -- in both type and
value -- between two things.

## Delta

`Delta` is a collection of zero of more `Difference`s.

`Diff` returns a `Delta` representing what differentiates two things from each
other. 

`Delta`'s methods provide a clean way for users to determine what exactly is
different, if anything, between two subjects being compared.

For example, the `Delta.DifferentExcept()` returns true if there were
differences between the two subjects excluding any differences at or below one
or more specified field paths.

# Functions

## Diff

`Diff` returns a `Delta` that contains a set of `Difference` structs that
describe a detected difference between two things.

### Differences between two scalars

```go
package main

import (
    "fmt"

    "github.com/jaypipes/delta"
)

func main() {
    var a = "x"
    var b = "y"

    d := delta.Diff(a, b)
    fmt.Println(d)
}
```

will output:

```
MODIFY x -> y
```

### Differences between two records

While the above is a perfectly acceptable use of `delta`, the library really
shines when comparing record (map, struct) things.

In the example below, we have two maps representing two simplified Kubernetes
Deployments, `deploy1` and `deploy2`. Use `delta.Diff()` to get the difference
between the two Deployments:

```go
package main

import (
    "fmt"

    "github.com/jaypipes/delta"
)

func main() {
	var deploy1 = map[string]any{
        "spec": map[string]any{
            "replicas": 1,
        },
        "status": map[string]any{
            "readyReplicas": 1,
            "observedGeneration": 1,
        },
    }
	var deploy2 = map[string]any{
        "spec": map[string]any{
            "replicas": 3,
        },
        "status": map[string]any{
            "readyReplicas": 2,
        },
    }

	d := delta.Diff(deploy1, deploy2)
	fmt.Println(d)
}
```

will output:

```
spec.replicas MODIFY 1 -> 3
status.observedGeneration REMOVE previous value: 1
status.readyReplicas MODIFY 1 -> 2
```

Differences contained in the `delta.Delta` indicate specific [field
paths](#fieldpath).

### Differences at a field path

Use `Delta.DifferencesAt()` to return the differences at a particular field
path. All differences at the specified field path "and below" are returned.

If we wanted to get the differences in the `status` field of our Deployment
maps, we would use `Delta.DifferencesAt(fieldpath.FromString("status"))`:

```go
package main

import (
    "fmt"

    "github.com/jaypipes/delta"
    "github.com/jaypipes/delta/fieldpath"
)

func main() {
	var deploy1 = map[string]any{
        "spec": map[string]any{
            "replicas": 1,
        },
        "status": map[string]any{
            "readyReplicas": 1,
            "observedGeneration": 1,
        },
    }
	var deploy2 = map[string]any{
        "spec": map[string]any{
            "replicas": 3,
        },
        "status": map[string]any{
            "readyReplicas": 2,
        },
    }

	d := delta.Diff(deploy1, deploy2)
    statusDiffs := d.DifferencesAt(fieldpath.FromString("status"))
    for _, statusDiff := range statusDiffs {
	    fmt.Println(statusDiff)
    }
}
```

will output:

```
status.observedGeneration REMOVE previous value: 1
status.readyReplicas MODIFY 1 -> 2
```

## Differences except at a field path

Use `Delta.DifferencesExcept()` to return any differences *other than those at
a particular field path*.

If we wanted to get the differences between our Deployment maps but did not
care about the `status` values, we would use
`Delta.DifferencesExcept(fieldpath.FromString("status"))`:

```go
package main

import (
    "fmt"

    "github.com/jaypipes/delta"
    "github.com/jaypipes/delta/fieldpath"
)

func main() {
	var deploy1 = map[string]any{
        "spec": map[string]any{
            "replicas": 1,
        },
        "status": map[string]any{
            "readyReplicas": 1,
            "observedGeneration": 1,
        },
    }
	var deploy2 = map[string]any{
        "spec": map[string]any{
            "replicas": 3,
        },
        "status": map[string]any{
            "readyReplicas": 2,
        },
    }

	d := delta.Diff(deploy1, deploy2)
    notStatusDiffs := d.DifferencesExcept(fieldpath.FromString("status"))
    for _, notStatusDiff := range notStatusDiffs {
	    fmt.Println(notStatusDiff)
    }
}
```

will output:

```
spec.replicas MODIFY 1 -> 3
```
