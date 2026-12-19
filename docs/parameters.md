# Parameters

Give the same directive different settings on different fields.
Tagex converts the arguments written in a tag into values your handler
can use directly.

## Introduction

The field supplies the value to process. The tag supplies the settings
for that operation. Keeping them separate lets one range check enforce
different bounds without a new implementation for each field.

In the [Quickstart](quick-start.md#2-read-the-tag), `Doors` holds a
door count. The tag `check:"range, min=2, max=4"` supplies the bounds.
The directive declares two exported fields to receive them.

```go
type RangeDirective struct {
	Min int `param:"min"`
	Max int `param:"max"`
}
```

Tagex puts `2` into `Min` and `4` into `Max` on a copy of the directive.
Only then does it call `Handle` with the door count. A parameter error
stops that operation before the handler sees the value.

## required and default

Parameters are required unless you say otherwise. Choose one of these
declarations for a field on the directive.

| Declaration | If the argument is absent | If the argument is supplied |
| --- | --- | --- |
| `param:"min"` or `param:"min, required=true"` | `*MissingParamError` | Convert the argument |
| `param:"min, required=false"` | Keep the existing field value | Convert the argument |
| `param:"min, default=2"` | Convert `2` | Convert the argument |

A default already makes the argument optional. Combining `default` with
either `required=true` or `required=false` causes `*ParamConflictError`,
even if the caller supplies the argument.

**Keeping a value and applying a default differ.** If the registered
template has `Min: 1` and the tag omits `min`, `required=false` keeps
one. With `default=2`, the handler sees two.

Tagex looks up arguments by name. If the same name occurs more than
once, the last value wins. An argument with no corresponding `param`
field is unused. A typo in an optional name can therefore leave a
default in effect without producing an error.

## Empty values

| Argument | Meaning |
| --- | --- |
| `sep=` | Malformed pair. Returns `*ParamParseError`. |
| `sep=''` | Explicit empty string. |
| `sep=' '` | One space. |
| No `sep` argument | Follow the required or default rule above. |

An explicit empty string still goes through conversion. It is valid for a
string parameter but fails the built-in integer conversion.

## Quoting values

A comma starts the next argument and a semicolon starts the next
directive. Enclose a value in single quotes to preserve these characters
or leading and trailing spaces. Within a quoted value, write two single
quotes for one literal apostrophe.

| Text inside the tag | Value passed to conversion |
| --- | --- |
| `with='[ops, eu; urgent] '` | `"[ops, eu; urgent] "` including the final space |
| `msg='it''s ready'` | `"it's ready"` |
| `pattern=a=b` | `"a=b"` because only the first equals sign splits the pair |

Go reads the struct tag before Tagex sees it. In this field declaration,
write two backslashes so that Go passes one to Tagex. The single quotes
keep the comma inside the pattern.

```go
type Input struct {
	Code string `check:"regex, pattern='\\d{1,3}'"`
}
```

A directive registered as `regex` receives `\d{1,3}` in its `pattern`
parameter. Your directive decides how to use it. See the [complete
punctuation example](cookbook.md#keep-punctuation-in-a-parameter).

## Default conversion

`tagex.DefaultConvert(fieldVal, raw, param)` takes a settable
`reflect.Value`, the argument text and the parameter name for diagnostics.
It chooses a parser using the destination's Go kind.

| Kind | How the value is read |
| --- | --- |
| `string` | Assign the text directly |
| `int` | `strconv.Atoi` |
| `int64` | `strconv.ParseInt` in base 10 |
| `float64` | `strconv.ParseFloat` with 64-bit precision |
| `bool` | `strconv.ParseBool` |

A failed parse returns `*ConversionError`. Other kinds, including slices
and unsigned integers, produce `*UnsupportedParamTypeError`. A named type
with an underlying supported kind uses that kind's conversion.

## Custom conversion with ParamConverter

Use a converter when a parameter has a meaning beyond its underlying
Go type. The directive implements this interface from package `tagex`.

```go
type ParamConverter interface {
	ConvertParam(field reflect.StructField, fieldValue reflect.Value, raw string) error
}
```

Tagex calls `ConvertParam` for **every** supplied or defaulted parameter
on that directive. `field` describes the parameter field on the directive.
`fieldValue` is where you store the result. `raw` contains the text after
Tagex has processed quoting.

Parse and assign the value before returning `nil`. Returning an error
stops the current segment. Use `tagex.NewConversionError(field, raw, target)`
to describe a rejected value. For primitive parameters handled by the
built-in converter, return the result of `tagex.DefaultConvert` and pass
the parameter name as its last argument.

The [list recipe](cookbook.md#parse-a-list-of-numbers) turns a single
argument into a slice of integers. Its [complete converter](https://raw.githubusercontent.com/tedla-brandsema/tagex/29cd98d808f1a81192c01172a857e267a06bda48/examples/custom-converter/main.go)
also shows how to delegate other kinds.

## Same type, different units

Two limits can both use an `int64` field named `Max` and still need
different parsers.

| Annotation | How the handler's limit is computed | Stored limit |
| --- | --- | ---: |
| `check:"bytes,max=10MiB"` | Multiply the whole MiB count by 1,048,576 | 10,485,760 bytes |
| `check:"duration,max=250ms"` | Parse a duration and require whole nonnegative milliseconds | 250 milliseconds |

The application registers `bytes` and `duration` with separate parsing
functions. The request data already uses bytes and milliseconds. Swapping
the literals produces conversion errors even if both request fields are
zero. Exceeding a correctly configured limit produces a handler error.

The [unit tests for these two directives](units_test.go) check the exact
limits, values just above them and the swapped arguments. From a Tagex
checkout, run `go test ./docs -run TestUnits -v`. These unit conventions
belong to those directives.

## Using parameters without directives

Use `tagex.ProcessParams` when you already have a map of string arguments.
Pass a pointer to a struct with exported parameter fields. For example,
inside a Go function that returns an error, you can write the following.

```go
type Config struct {
	Port int    `param:"port"`
	Host string `param:"host, default=localhost"`
}

var cfg Config
if err := tagex.ProcessParams(&cfg, map[string]string{"port": "8080"}); err != nil {
	return err
}
```

Here `cfg.Port` is `8080` and `cfg.Host` is `"localhost"`. The map
already contains individual values, so leave out tag quoting.
`ProcessParams` writes directly to the supplied struct. If a later
field fails, earlier assignments can remain. Parameter errors are
returned directly without a `ProcessError` wrapper.
