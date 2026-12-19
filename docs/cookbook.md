# Cookbook

Run the commands from the repository root. The excerpts come from tests in
package `tagex`, so they use unqualified function names. In your own package,
use `tagex.NewTag` and `tagex.MustRegisterDirective`. For a standalone program,
start with the [range lesson](quick-start.md).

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

A job requests 32 workers but its tier permits 12. If the job can run with
fewer workers, use a mutation that caps the value at 12. If scaling it down
would change the result, reject the request with an evaluation instead.
[Run the clamp example](../examples/mutate/) to see the same choice applied
to a volume setting.

## Parse a list of numbers

The default converter handles scalar values. For a parameter like
`addends=1|2|3`, let the directive split the string and parse the numbers.
Run `go test -run '^Example_paramConverter$' .` to see the check that adding
them to 10 produces 16. The [converter program](../examples/custom-converter/)
also shows how to delegate other parameters to the default converter.

## Act on success

An import should only enqueue a record after every rule has passed. Put
that action in the input's success hook, and handle an enqueue error at
the call site. Use a failure hook for processing errors. A failed
precondition needs its own handling. Follow the [execution order](architecture.md#execution-order)
and run `go test -run '^TestDocumentedLifecycle$' .` to check the paths.
