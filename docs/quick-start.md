# Learn · Four doors or five?

A car can have between two and four doors under this example policy.
Can the same Go code check both cars without changing either one?

![The check tag selects range with bounds 2 and 4. Four passes and five exceeds the maximum.](assets/range-directive.svg)

## Run the example

With Go 1.22 or later, run `go run ./examples/validate` at the repository root.
To try the complete program below in an existing Go module, install
`go get github.com/tedla-brandsema/tagex@v0.5.0` and save it as `main.go`.

<!-- validate -->
```go
// Validate runs an EvalMode directive that checks an int field falls within a
// range, without changing the field.
package main

import (
	"fmt"

	"github.com/tedla-brandsema/tagex"
)

// RangeDirective checks that an int field is within [Min, Max].
// Min and Max are filled from the tag args before Handle runs.
type RangeDirective struct {
	Min int `param:"min"`
	Max int `param:"max"`
}

func (d *RangeDirective) Name() string              { return "range" }
func (d *RangeDirective) Mode() tagex.DirectiveMode { return tagex.EvalMode }

func (d *RangeDirective) Handle(val int) (int, error) {
	if val < d.Min || val > d.Max {
		return val, fmt.Errorf("value %d out of range [%d, %d]", val, d.Min, d.Max)
	}
	return val, nil
}

type Car struct {
	Name  string
	Doors int `check:"range, min=2, max=4"`
}

func main() {
	checkTag := tagex.NewTag("check")
	tagex.MustRegisterDirective(checkTag, &RangeDirective{})

	cars := []Car{
		{Name: "Citroën 2CV", Doors: 4},
		{Name: "VW Golf", Doors: 5},
	}

	for _, car := range cars {
		if err := checkTag.ProcessStruct(&car); err != nil {
			fmt.Printf("%s failed: %v\n", car.Name, err)
			continue
		}
		fmt.Printf("%s passed\n", car.Name)
	}
}
```
<!-- end -->

## Read the result

<!-- result -->
```text
Citroën 2CV passed
VW Golf failed: tag "check" error: directive processing field "Doors" directive "range": value 5 out of range [2, 4]
```
<!-- end -->

1. **Register the rule.** The tag key `check` selects the registry. The name
   returned by `Name()` connects the word `range` to this handler.
2. **Bind its inputs.** The `param` tags map `min=2` and `max=4` onto a
   copy of the directive. Both endpoints are included.
3. **Evaluate the field.** Four equals the maximum and passes. Five exceeds
   it. The error identifies the field and the rule. In `EvalMode`, the car
   still has five doors after the call.

Try setting the maximum to five in your own copy. Both cars should pass.
For applications, [inspect the error type](errors.md#validation-failures-vs-framework-errors)
instead of comparing the message.

Next, [change a value with a chain](cookbook.md#normalize-a-name) or
[trace the callbacks](architecture.md#execution-order).
