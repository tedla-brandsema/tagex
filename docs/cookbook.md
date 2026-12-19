# Cookbook

Run the commands from the repository root. The first two excerpts come from tests in
package `tagex`, so they use unqualified function names. In your own package,
use `tagex.NewTag` and `tagex.MustRegisterDirective`. For a standalone program,
see the [worker policy](#limit-a-setting) or the [range lesson](quick-start.md).

## Normalize a name

A CSV import supplies `"  ada  "`. Trim the surrounding spaces and uppercase
the result. The second directive receives the first directive's output.

<!-- chain -->
```go
cleanTag := NewTag("clean")
MustRegisterDirective(cleanTag, &trimExample{})
MustRegisterDirective(cleanTag, &upperExample{})

type User struct {
	Name string `clean:"trim;upper"`
}

user := User{Name: "  ada  "}
_ = cleanTag.ProcessStruct(&user)
fmt.Printf("%q\n", user.Name)
// Output: "ADA"
```
<!-- end -->

Run `go test -run '^Example_chainedDirectives$' .` for the
[complete example](../example_test.go). To reject overly long names after
cleaning, see the [account import](../examples/chained/).

## Keep punctuation in a parameter

A prefix contains both a comma and a semicolon. Single quotes keep those
characters and the trailing space inside one value.

<!-- quote -->
```go
renderTag := NewTag("render")
MustRegisterDirective(renderTag, &prefixExample{})

type Line struct {
	Text string `render:"prefix, with='[a, b; c] '"`
}

line := Line{Text: "hello"}
_ = renderTag.ProcessStruct(&line)
fmt.Println(line.Text)
// Output: [a, b; c] hello
```
<!-- end -->

Run `go test -run '^Example_quotedValue$' .`.
See the [quoting rules](parameters.md#quoting-values) for embedded quotes.

## Limit a setting

A job requests twelve workers. The free plan allows four and the premium
plan allows sixteen. If the work can run with fewer workers, cap the
request. If reducing the count would change the result, reject it instead.

The field declares `plan:"limit"`. The caller selects the plan at runtime
by passing **one** of two registries. Both define `limit`, each with its own
ceiling. Passing both to the same walk would apply both limits.

Run `go run ./examples/policy` to compare the same request under both plans.

<!-- policy -->
```go
// Policy applies different worker limits to the same job definition.
package main

import (
	"fmt"

	"github.com/tedla-brandsema/tagex"
)

type limit struct{ ceiling int }

func (*limit) Name() string              { return "limit" }
func (*limit) Mode() tagex.DirectiveMode { return tagex.MutMode }
func (d *limit) Handle(n int) (int, error) {
	if n < 1 {
		return n, fmt.Errorf("workers must be positive")
	}
	return min(n, d.ceiling), nil
}

func policy(ceiling int) *tagex.Tag {
	tag := tagex.NewTag("plan")
	tagex.MustRegisterDirective(tag, &limit{ceiling: ceiling})
	return tag
}

type Job struct {
	Workers int `plan:"limit"`
	queued  bool
}

func (j *Job) Success() error {
	j.queued = true // Stand in for a queue operation.
	return nil
}

func main() {
	free, premium := policy(4), policy(16)
	for _, request := range []struct {
		plan    *tagex.Tag
		workers int
	}{{free, 12}, {premium, 12}, {free, 0}} {
		job := Job{Workers: request.workers}
		err := request.plan.ProcessStruct(&job)
		fmt.Printf("requested=%d workers=%d queued=%t error=%t\n", request.workers, job.Workers, job.queued, err != nil)
	}
}
```
<!-- end -->

<!-- policy-output -->
```text
requested=12 workers=4 queued=true error=false
requested=12 workers=12 queued=true error=false
requested=0 workers=0 queued=false error=true
```
<!-- end -->

The first two jobs reach `Success` with different worker counts. Zero
workers is invalid under either plan, so the third job never reaches the
queue. Each attempt starts with a fresh job because the cap changes it
in place. For a fixed limit in the annotation itself, see the
[volume example](../examples/mutate/).

## Parse a list of numbers

The default converter handles scalar values. For a parameter like
`addends=1|2|3`, let the directive split the string and parse the numbers.
Run `go test -run '^Example_paramConverter$' .` to see the check that adding
them to 10 produces 16. The [converter program](../examples/custom-converter/)
also shows how to delegate other parameters to the default converter.

## Act on success

The [job example](#limit-a-setting) separates a reusable field operation
from a decision about the whole job. A preview could use the same directive
on a different root type with no queue hook.

Entering `Success` means the selected field walk succeeded. Enqueuing can
still fail. Return that error and check the result of `ProcessStruct`.
`Failure` handles walk failures only. If `Before` acquires a resource,
arrange cleanup for every exit path, including errors in `Before` or
`Success`. Tagex cannot undo external writes. Follow the [execution order](architecture.md#execution-order)
and run `go test -run '^TestDocumentedLifecycle$' .` to check the paths.
