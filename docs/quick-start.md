# Quickstart

Use a struct tag to check the number of doors in a car listing. Change the
accepted range without rewriting the code that checks it.

## Introduction

Suppose you're importing listings from two dealers. Your catalog counts
side doors. One dealer counts the rear hatch as a door too. A hatchback
with four side doors can arrive with a count of five. Silently changing
that five to a four would hide a disagreement about what the number means.

For this import, you decide to accept counts from two through four and
flag anything else for review. The bounds belong to the catalog. The
operation itself, checking whether an integer falls within a range,
could apply to many fields.

Tagex calls a named operation a **directive**. You'll use a directive
called `range` and put the bounds on the `Doors` field. When your program
asks Tagex to process a car, Tagex reads those bounds and calls your
directive with the door count. The check leaves the original count intact.

### Prerequisites

You'll need a plain-text editor, [Go 1.22 or newer](https://go.dev/dl/)
and internet access to download the library. It helps to recognize a
Go struct and a method. You can run this example without cloning the
Tagex repository.

#### Prepare a working folder

Create an empty folder named `tagex-demo` in your file manager. If you're
following a cookbook recipe, use a new folder for that recipe instead.
Open a terminal in the folder so that Go creates the example files there.

- **Windows**. Open the folder in File Explorer. Click the address bar,
  type `powershell` and press Enter.
- **macOS**. Press Command-Space, type `Terminal` and press Return. Type
  `cd` followed by a space. Drag the folder from Finder into Terminal
  and press Return.
- **Linux**. Open the folder in your file manager. Right-click the empty
  area and choose **Open in Terminal**. If that option is missing, open
  Terminal, type `cd` followed by a space, drag the folder into the
  terminal and press Enter.

Type `pwd` and press Enter. The path should end with your folder's name.
If it doesn't, repeat the steps above. Run `go version`. Look for
`go1.22` or later. If the command is missing, [install Go](https://go.dev/doc/install),
then reopen the terminal in your folder.

#### Add Tagex to your program

Run these commands one at a time in the terminal.

<!-- install -->
```sh
go mod init example.com/tagex-demo
go get github.com/tedla-brandsema/tagex@v0.5.0
```
<!-- end -->

The first command creates `go.mod`, the file that identifies this Go
module. The second adds Tagex v0.5.0 as a dependency. Run `ls` and
look for `go.mod` and `go.sum`. If Go says `go.mod already exists`,
check `pwd` before continuing. Use a fresh folder to avoid changing
another project's dependencies.

If you came from the [cookbook](cookbook.md#find-an-example), return to
your recipe now and use its program.

## 1. Save the program

Right-click [main.go](https://raw.githubusercontent.com/tedla-brandsema/tagex/29cd98d808f1a81192c01172a857e267a06bda48/examples/validate/main.go) and choose
**Save Link As**. Save it in `tagex-demo` beside `go.mod`.
Alternatively, copy the complete program below into a plain-text file
named `main.go`.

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

Run `ls` in the terminal. If the file is called `main.go.txt`, rename it
to `main.go`. Open it in your editor and find the `Doors` field.

## 2. Read the tag

The text between backticks after `Doors int` is a Go struct tag. Read
`check:"range, min=2, max=4"` in three parts.

1. **Which fields?** `tagex.NewTag("check")` creates a place to register
   operations for the key `check`. The `Name` field has no such tag,
   so this check skips it.
2. **Which operation?** `MustRegisterDirective` registers your
   `RangeDirective` under the name returned by `Name()`. That's what
   connects the word `range` on the field to the code in `Handle`.
3. **Which bounds?** The `param` tags tell Tagex to put `2` into `Min`
   and `4` into `Max` on a copy of the directive. The field value goes
   to `Handle` as the integer `val`.

![The check key selects range. The bounds include four doors and exclude five.](assets/range-directive.svg)

## 3. Run the check

Each call to `checkTag.ProcessStruct(&car)` passes a pointer to one car.
The method checks the tagged field and returns an error if the rule
rejects the value. Run the program from the folder containing `main.go`.

<!-- run -->
```sh
go run main.go
```
<!-- end -->

<!-- result -->
```text
Citroën 2CV passed
VW Golf failed: tag "check" error: directive processing field "Doors" directive "range": value 5 out of range [2, 4]
```
<!-- end -->

**The second line is expected.** The Citroën is exactly at the upper
bound. The Golf exceeds it. The error tells you which field failed
(`Doors`), which operation rejected it (`range`) and which values are
allowed (`[2, 4]`). The program prints that error and continues.

The directive uses `EvalMode`. Tagex checks the error from `Handle`
and ignores its returned integer. The original count of five remains available
for review.

## 4. Change the policy

Suppose the catalog now accepts listings that count the hatch. What
should happen to the Golf if the upper bound becomes five?

On the `Doors` field in `main.go`, change only `max=4` to `max=5`.
Save the file and run `go run main.go` again.

<!-- accepted -->
```text
Citroën 2CV passed
VW Golf passed
```
<!-- end -->

Both listings now pass. The comparison in `Handle` stayed the same.
Changing the upper bound changes which counts you accept. It cannot
tell you whether a particular dealer counted the hatch. If you need
side-door counts, keep the original limit and clarify the data with
the dealer.
If the old result still appears, check that you saved the file in the
folder printed by `pwd`.

If you see `unknown directive`, compare the first word inside the
tag's quotes with the string returned by `Name()`. Restore `range`
in both places and rerun the program.

## What if both listings pass unexpectedly?

A tag key is easy to mistype. If the field says `checks` and the registry
looks for `check`, Tagex skips the tag. No rule ran, so there is no
rejection to report. Restore `check` on the field and `max=4`, then
run the program again. The Golf should fail. Keeping a case you expect
to fail helps confirm that the rule actually runs.

## Where to go next

[Normalize a name before checking it](cookbook.md#normalize-a-name),
[inspect a failure in Go](errors.md#validation-failures-vs-framework-errors)
or [trace the call through Tagex](architecture.md#from-tag-to-handler).
You can delete the demo folder when you're finished.
