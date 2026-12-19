# Parameters

A directive can declare parameters by tagging its own fields with `param`. The
library reads the tag args and fills those fields before `Handle` runs.

```go
type RangeDirective struct {
	Min int `param:"min"`
	Max int `param:"max"`
}
```

Applied as `check:"range, min=2, max=4"`, the args `min=2` and `max=4` are
assigned to `Min` and `Max`.

## required and default

A `param` tag accepts two options that control what happens when the arg is
absent:

| Tag                              | Arg provided | Result                                   |
| -------------------------------- | ------------ | ---------------------------------------- |
| `param:"min"`                    | yes          | uses the arg value                       |
| `param:"min"`                    | no           | error: `*MissingParamError`              |
| `param:"min, required=false"`    | yes          | uses the arg value                       |
| `param:"min, required=false"`    | no           | skipped; field left unchanged            |
| `param:"min, default=2"`         | yes          | uses the arg value (default ignored)     |
| `param:"min, default=2"`         | no           | uses the default value                   |
| `param:"min, required=true, default=2"` | any   | error: `*ParamConflictError`             |

Parameters are **required by default**. Setting both `required` and `default` is
a conflict — `default` already implies the parameter is optional.

Whichever value is chosen still goes through conversion and can fail with a
`*ConversionError`.

## Empty values

An arg with an empty value — `check:"greet, sep="` — is **rejected** at parse
time with a `*ParamParseError` ("malformed key value pair"). This is deliberate:
a stray `sep=` is far more often a typo than an intentional empty string, so the
library fails loud rather than silently accepting it.

If you genuinely want an empty string, make it explicit one of three ways:

- Quote it: `sep=''` is an explicit empty string (see [Quoting](#quoting-values)).
- Mark the param optional and omit the arg — a missing `required=false` param
  leaves the field at its zero value, which for a `string` is `""`:

  ```go
  type Greeter struct {
      Sep string `param:"sep, required=false"`
  }
  // check:"greet"  ->  Sep == ""
  ```

- Or implement `ParamConverter` and map a sentinel of your choosing (for
  example `sep=none`) to `""` in your own logic.

## Quoting values

By default a value is delimited by the reserved characters around it: only the
first `=` in a pair splits key from value (so `pattern=a=b` gives value `a=b`),
but a `,` ends the pair and a `;` ends the directive. To put `,`, `;`, `=`, or
significant leading/trailing whitespace **inside** a value, wrap it in single
quotes:

```go
type Rule struct {
    Pattern string `param:"pattern"`
}
// val:"regex, pattern='\d{1,3}'"  ->  Pattern == `\d{1,3}`
```

Single quotes are used because the struct-tag value is already delimited by
double quotes (`val:"..."`) and Go raw strings by backticks. Inside the quotes
`,`, `;`, and `=` are literal. To include a literal single quote, double it
(`''`): `msg='it''s here'` yields `it's here`. Whitespace inside the quotes is
preserved, so `sep=' '` is a single space and `sep=''` is the empty string.

This replaces the older advice to route structured values through a
`ParamConverter` to dodge the delimiters — quoting handles the embedding
directly. (A `ParamConverter` is still the tool for parsing a quoted value into a
richer type, e.g. splitting `'1|2|3'` into a `[]int`.)

## Default conversion

Out of the box, `param` fields may be `string`, `int`, `int64`, `float64`, or
`bool`. Values are parsed with `strconv`; an unparseable value yields a
`*ConversionError`, and an unsupported field type yields a
`*UnsupportedParamTypeError`.

## Custom conversion with ParamConverter

To accept richer types (slices, custom formats), implement `ParamConverter` on
the directive:

```go
type ParamConverter interface {
	ConvertParam(field reflect.StructField, fieldValue reflect.Value, raw string) error
}
```

When a directive implements it, `ConvertParam` is called for **every** parameter
on that directive instead of the default converter. Handle the types you care
about, and call `tagex.DefaultConvert` to fall back to the built-in conversions
for the rest:

```go
func (d *SumDirective) ConvertParam(field reflect.StructField, fieldValue reflect.Value, raw string) error {
	if field.Type.Kind() == reflect.Slice && field.Type.Elem().Kind() == reflect.Int {
		// parse raw ("1|2|3") into []int and set fieldValue
		return nil
	}
	return tagex.DefaultConvert(fieldValue, raw, field.Tag.Get("param"))
}
```

`DefaultConvert` is also usable on its own — if you only need to map primitive
tag args onto a struct's fields, you can call it directly instead of registering
a directive.

See the [custom-converter example](../examples/custom-converter/) for a complete
program.

## Same type, different units

A parameter's Go type alone cannot tell you how to interpret a literal.
Consider two limits that both end up in an `int64` field called `Max`.

| Annotation | How the directive interprets `max` | Stored limit |
| --- | --- | ---: |
| `check:"bytes,max=10MiB"` | Multiply the whole MiB count by 1,048,576 | 10,485,760 bytes |
| `check:"duration,max=250ms"` | Parse a duration and require whole milliseconds | 250 milliseconds |

The application registers `bytes` and `duration` with separate parsing
functions. Their `ConvertParam` methods convert the tag argument before
`Handle` sees the field. The request data already uses bytes and milliseconds.
Swapping the literals produces two conversion errors even if both input
fields are zero. Exceeding a correctly configured limit instead produces
a handler error.

Run `go test ./docs -run TestUnits -v` for the [complete implementation](units_test.go)
and checks at both limits. These units are conventions of the example
directives. Applications can define their own.

## Using parameters without directives

The parameter layer stands on its own. If all you need is to map a set of string
args onto a struct's `param`-tagged fields, call `ProcessParams` directly — no
`Tag`, directive, or `ProcessStruct` required:

```go
type Config struct {
	Port int    `param:"port"`
	Host string `param:"host, default=localhost"`
}

var cfg Config
err := tagex.ProcessParams(&cfg, map[string]string{"port": "8080"})
// cfg.Port == 8080, cfg.Host == "localhost"
```

`ProcessParams`, `DefaultConvert`, and the `ParamConverter` hook are usable
independently of the directive machinery — import Tagex and use only the
parameter part. Because this is a lower layer, its failures are the
parameter-specific typed errors (`*MissingParamError`, `*ConversionError`,
`*ParamConflictError`, `*UnsupportedParamTypeError`) returned **directly**, not
wrapped in `*ProcessError`. The `*ProcessError` envelope belongs to the
directive-processing layer (`ProcessStruct`); branch on the specific types with
`errors.As` here.
