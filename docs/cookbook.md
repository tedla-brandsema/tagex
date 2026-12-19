# Cookbook

[Find a recipe](#find-an-example) for cleaning field values, choosing
a policy, interpreting parameters or reporting several problems at once.

## Introduction

When a field contains an unexpected value, the right response depends
on what that value means. Removing extra spaces from a username can
preserve what the person typed. Silently changing the quantity on an
order could change what they buy.

Tagex leaves that choice to the directive you register. Use `MutMode`
when the replacement is a value you're prepared to keep. Use `EvalMode`
when you need to report a problem and leave the field available for
review. You can combine the two, but a failed check won't undo an
earlier change.

### Prerequisites

You'll need a text editor, Go 1.22 or newer and internet access to
download Tagex v0.5.0. Each example is independent.

1. [Open a terminal in a new folder](quick-start.md#prepare-a-working-folder)
   and [add Tagex](quick-start.md#add-tagex-to-your-program). Stop when
   you see `go.mod` and `go.sum`. You can reuse the same module if you
   save your previous program elsewhere before replacing `main.go`.
2. Right-click the recipe's `main.go` link and choose **Save Link As**,
   or copy its complete program into your editor. Save it as `main.go`
   beside `go.mod`. Run `ls` to check the filename.
3. Run `go run main.go` from that folder. After an edit, save and repeat
   the same command. If Go cannot find the module, run `pwd` and check
   that your terminal is in the folder containing `go.mod`.

<!-- recipes -->
## Find an example

1. [Normalize a name](#normalize-a-name)
2. [Keep punctuation in a parameter](#keep-punctuation-in-a-parameter)
3. [Limit a setting](#limit-a-setting)
4. [Parse a list of numbers](#parse-a-list-of-numbers)
5. [Act on success](#act-on-success)
6. [Clamp a value to a fixed range](#clamp-a-value-to-a-fixed-range)
7. [Report several invalid items](#report-several-invalid-items)
<!-- end -->

---

**Example 1 of 7**

## Normalize a name

[Set up the example folder](#prerequisites). Save [main.go](https://raw.githubusercontent.com/tedla-brandsema/tagex/29cd98d808f1a81192c01172a857e267a06bda48/examples/chained/main.go)
there and open it in your editor.

An account import contains padded usernames. A length check on the raw
input counts the spaces, even though the application discards them.
The name you store is the one you want to check.

Find the tag `clean:"trim;lower;maxlen, n=12"` on `Username`.
Each semicolon starts the next operation. The program registers three
directives. The first removes surrounding whitespace, the second
lowercases the result and the last checks its length.

Run `go run main.go`.

<!-- chain -->
```text
normalized to "ada"
rejected: tag "clean" error: directive processing field "Username" directive "maxlen": "thelongestusername" is longer than 12 characters
```
<!-- end -->

Look at the value in the error. It has already been trimmed and
lowercased. The check sees the results of both changes, and they stay
in the field even when the check fails.

**See why order matters.** Change `n=12` to `n=3` and rerun. The first
name still passes because `ada` is three bytes. Now replace the tag
with `clean:"maxlen, n=3;trim;lower"` and rerun. Both names fail.
The first error shows `"  Ada  "` with the spaces still present.

This example calls Go's `len` on a string, so the limit counts bytes.
For names outside ASCII, decide whether your rule should count bytes,
Unicode code points or user-perceived characters.

---

**Example 2 of 7**

## Keep punctuation in a parameter

[Set up the example folder](#prerequisites) and save this program as `main.go`.

A ticket title needs a routing label. Its comma and semicolon are
part of the label, but Tagex normally reads them as separators. Put
single quotes around the whole argument value, including the space
that should separate the label from the title.

<!-- quote -->
```go
package main

import (
	"fmt"

	"github.com/tedla-brandsema/tagex"
)

type Prefix struct {
	With string `param:"with"`
}

func (*Prefix) Name() string              { return "prefix" }
func (*Prefix) Mode() tagex.DirectiveMode { return tagex.MutMode }
func (p *Prefix) Handle(s string) (string, error) {
	return p.With + s, nil
}

type Ticket struct {
	Title string `render:"prefix, with='[ops, eu; urgent] '"`
}

func main() {
	render := tagex.NewTag("render")
	tagex.MustRegisterDirective(render, &Prefix{})

	ticket := Ticket{Title: "Restart worker"}
	if err := render.ProcessStruct(&ticket); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(ticket.Title)
}
```
<!-- end -->

Run `go run main.go`. The quotes disappear and the punctuation stays.

<!-- quote-output -->
```text
[ops, eu; urgent] Restart worker
```
<!-- end -->

Remove just the space between `]` and the closing single quote. Save
and rerun. The result now contains `]Restart`. For a literal apostrophe,
use two single quotes inside the value. See [quoting values](parameters.md#quoting-values).

---

**Example 3 of 7**

## Limit a setting

[Set up the example folder](#prerequisites). Download
[main.go](https://raw.githubusercontent.com/tedla-brandsema/tagex/29cd98d808f1a81192c01172a857e267a06bda48/examples/policy/main.go) or save the program below.

A job requests twelve workers. The free plan allows four and the
premium plan allows sixteen. The work can run with fewer workers,
so cap the request at the plan's limit. Zero workers would prevent
the job from running at all, so reject that request.

The job type is the same on both plans. Its field says `plan:"limit"`.
The caller picks one of two registries, each with a different ceiling.
The limit comes from the current account and can change between calls.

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

Run `go run main.go`.

<!-- policy-output -->
```text
requested=12 workers=4 queued=true error=false
requested=12 workers=12 queued=true error=false
requested=0 workers=0 queued=false error=true
```
<!-- end -->

Read the rows in order. The free plan reduces twelve to four. The
premium plan keeps twelve. Both jobs reach `Success`, which marks
them as queued. The third request fails before it can be queued.

Change `policy(4)` to `policy(8)` and run again. Only the first row's
worker count changes. Passing both registries to the same call would
apply both ceilings. The second ceiling cannot restore workers already
removed by the first.

---

**Example 4 of 7**

## Parse a list of numbers

[Set up the example folder](#prerequisites) and save
[main.go](https://raw.githubusercontent.com/tedla-brandsema/tagex/29cd98d808f1a81192c01172a857e267a06bda48/examples/custom-converter/main.go).

An inventory adjustment adds three quantities to a starting count.
The tag supplies `addends=1|2|3` as a single string. Your calculation
needs three integers. The default converter handles individual numbers,
so this directive implements `ConvertParam` to split the list at each
vertical bar and parse every part.

Run `go run main.go`.

<!-- sum -->
```text
count: 16
```
<!-- end -->

The count starts at ten. The handler adds one, two and three before
Tagex writes the new count back.

Change the tag to `addends=1|two|3` and run again. The error names
`Count`, `sum` and `addends`. Conversion failed before `Handle` could
add anything. Replace `two` with `2` and rerun to recover.
[Custom conversion](parameters.md#custom-conversion-with-paramconverter)
explains how to reuse the default converter for other parameters.

---

**Example 5 of 7**

## Act on success

[Set up the example folder](#prerequisites) and save a fresh copy of the
[job program](#limit-a-setting) as `main.go`. You can also download
[main.go](https://raw.githubusercontent.com/tedla-brandsema/tagex/29cd98d808f1a81192c01172a857e267a06bda48/examples/policy/main.go) directly.

A limit applies to one field. Queuing a job depends on the whole job
being ready. Putting the queue action inside `Handle` could send the job
before a later field fails. The program puts that action in `Job.Success`.
It uses a boolean to stand in for the queue.

Run `go run main.go`. Look for `queued=true` on the first two rows.
The third job has no workers and stays out of the queue.

**What if the queue is offline?** In `main.go`, replace the entire
`Success` method with this version. Leave the other code intact.

<!-- offline -->
```go
func (j *Job) Success() error {
	return fmt.Errorf("queue offline")
}
```
<!-- end -->

Save and run `go run main.go` again.

<!-- offline-output -->
```text
requested=12 workers=4 queued=false error=true
requested=12 workers=12 queued=false error=true
requested=0 workers=0 queued=false error=true
```
<!-- end -->

The first job still has four workers. Its field rule succeeded, but
queuing failed. The last job never reached `Success`. All three calls
returned errors, and none queued a job. Always check the error returned
by `ProcessStruct`. A failed `Success` hook does not trigger `Failure`.
See [hook order](hooks.md#hook-order).

---

**Example 6 of 7**

## Clamp a value to a fixed range

[Set up the example folder](#prerequisites) and save
[main.go](https://raw.githubusercontent.com/tedla-brandsema/tagex/29cd98d808f1a81192c01172a857e267a06bda48/examples/mutate/main.go).

A volume control accepts settings from zero to one hundred. The product
should use the nearest valid setting when an old configuration exceeds
that range. Here the bounds belong to the field, so the tag itself
supplies them in `settings:"clamp, min=0, max=100"`.

Run `go run main.go`.

<!-- clamp -->
```text
clamped volume: 100
```
<!-- end -->

The program starts with `Volume: 250`. The handler returns the upper
bound and `MutMode` writes it back. Change the input to `Volume: -5`
and run again. The stored volume becomes zero.

If the limits depend on who is making the request, [choose a policy at
runtime](#limit-a-setting). If the original value must survive a failed
check, use an [evaluation directive](quick-start.md).

---

**Example 7 of 7**

## Report several invalid items

[Set up the example folder](#prerequisites) and save this program as `main.go`.

A shopper submits three quantities. Two need corrections. If checkout
stops on the first invalid item, the shopper has to submit the order
again to discover the second one.

Use `ProcessStructAll` to collect field errors. The tag belongs on
`Item.Quantity`. Tagex visits each item in the order and includes the
slice index in the error path.

<!-- report -->
```go
package main

import (
	"errors"
	"fmt"

	"github.com/tedla-brandsema/tagex"
)

type Positive struct{}

func (*Positive) Name() string              { return "positive" }
func (*Positive) Mode() tagex.DirectiveMode { return tagex.EvalMode }
func (*Positive) Handle(n int) (int, error) {
	if n < 1 {
		return n, fmt.Errorf("quantity must be positive, got %d", n)
	}
	return n, nil
}

type Item struct {
	Quantity int `check:"positive"`
}

type Order struct {
	Items []Item
}

func main() {
	check := tagex.NewTag("check")
	tagex.MustRegisterDirective(check, &Positive{})

	order := Order{Items: []Item{{Quantity: 0}, {Quantity: 3}, {Quantity: -2}}}
	err := check.ProcessStructAll(&order)
	if err == nil {
		fmt.Println("Order accepted")
		return
	}

	joined, ok := err.(interface{ Unwrap() []error })
	if !ok {
		fmt.Println(err)
		return
	}
	for _, failure := range joined.Unwrap() {
		var field *tagex.ProcessError
		if errors.As(failure, &field) {
			fmt.Printf("%s: %v\n", field.FieldPath, field.Cause)
		}
	}
}
```
<!-- end -->

Run `go run main.go`.

<!-- report-output -->
```text
Items[0].Quantity: quantity must be positive, got 0
Items[2].Quantity: quantity must be positive, got -2
```
<!-- end -->

Indices start at zero. The first and third quantities failed. The second
item had a quantity of three, so it needs no correction.

Change `0` and `-2` to `1` in the order and run again. The program prints
`Order accepted`. If a single field has several chained checks, its
chain still stops at the first failure. See [collecting every error](errors.md#collecting-every-error).
