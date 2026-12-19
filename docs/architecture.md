# Tagex architecture

Tagex uses reflection to find tagged fields and typed Go methods to
process their values. A registry connects the two.

## Introduction

A field operation needs to know what to do with a value. It shouldn't
also need to know how to find that value inside every struct that uses
it. Tagex separates those jobs. A walker inspects the data structure
and selects a handler. Your handler receives a value of the type it
declares.

Three pieces of the system have different lifetimes.

| Component | State | Lifetime |
| --- | --- | --- |
| Registry (`*Tag`) | One tag key and its named directive templates | Reuse after setup |
| Directive copy | The settings for one operation on one field | One invocation |
| Root struct | The data and optional hooks around the walk | Owned by the caller |

## From tag to handler

Consider the [Quickstart](quick-start.md) field `Doors int` with the tag
`check:"range, min=2, max=4"`. There are two separate inputs to the
handler. The annotation tells it which counts are allowed. The current
car supplies the count to check.

1. The caller passes a car and the registry for `check`. The walker
   finds `Doors` and reads the tag with that key.
2. The word `range` selects a registered template. Tagex copies it
   and puts `2` and `4` into the copy's `Min` and `Max` fields.
3. For a five-door listing, the handler receives `5`. The range check
   rejects it. The error carries the path `Doors` and the name `range`.
   The original value is still five.

If another field uses the same directive with a different upper bound,
it receives a fresh copy. The first field's settings cannot overwrite
the second field's integer bounds.

![A reusable registry supplies a directive template. Field metadata configures a copy. The typed handler receives the field value and only a successful mutation writes back.](assets/dispatch.svg)

The [registry](../tag.go) maps a directive name to an implementation
within one tag key. This lets two libraries give the same name different
meanings. The caller passes the registries to use on each walk. Passing
the same pointer twice runs it once. Distinct registries sharing a key
both see that key's annotation.

A registry can hold handlers for many Go types. Internally a
[generic wrapper](../directive.go) presents a common interface to the
walker. It checks the reflected field against the handler's type and calls
`Handle(T) (T, error)`. The handler itself works with ordinary Go values.

### Where configuration lives

The [scanner](../scan.go) splits the annotation into ordered segments,
respecting quotes around parameter values. Each segment selects a registered
template. Tagex makes a shallow copy of the directive and binds arguments
to the copy's `param` fields before calling the handler. Two fields can
therefore use different bounds without changing the registered template.
A shallow copy still shares data behind pointers, slices and maps.
Synchronize access to any shared mutable state.

The [parameter binder](../param.go) handles defaults, required arguments
and conversion. A `ParamConverter` takes responsibility for conversion
and can delegate individual types to `DefaultConvert`. The same binder is
[available independently](parameters.md#using-parameters-without-directives)
through `ProcessParams`, even when there is no tag registry or field walk.

### Choosing behavior at runtime

Use a tag parameter when the setting belongs to the field definition.
When it depends on the caller, configure the directive at registration
and select the registry for that call. The [worker policy](cookbook.md#limit-a-setting)
uses the same annotation under two account plans. In both cases the root
struct owns the decision to enqueue the job after processing succeeds.

## Execution order

The call checks the root pointer and tags before running any hooks.
It holds read locks on the selected registries through the walk and hooks.
Register directives during setup. Registration inside a handler or hook
on a participating tag would wait for the current call to release its
own read lock.

The root's optional `Before` runs once. For each exported field the walker
tries tags in caller order, then descends into the field's current value.
Nested structs and collections contribute to the field path. They share
the root's lifecycle. See [traversal boundaries](directives.md#nested-structs-and-collections).

![After input checks, Before may exit early. The walk selects either Failure or Success. Neither post-processing hook invokes the other.](assets/lifecycle.svg)

A directive error stops its chain. `ProcessStruct` returns from the walk
immediately. `ProcessStructAll` continues with remaining tags and fields
and joins field errors. A structural failure such as reaching the depth
limit terminates either walk. [Typed errors](errors.md) preserve the
processing stage and, where available, the field path, tag and directive.

The walk selects at most one post-processing hook on the root. An error from `Success`
propagates to the caller without invoking `Failure`. The [hook reference](hooks.md)
also explains how to invoke hooks outside a walk.

## Mutation and recovery

`EvalMode` ignores the returned value. A successful `MutMode` writes it
back before the next segment reads the field. For example, trimming
`"  ab  "` before a three-byte minimum check makes the check fail.
Reversing the operations checks the padded string and leaves a two-byte
result. [Ordering the checks](directives.md#chaining-directives) changes
which value they evaluate. It cannot provide rollback.

A map adds another step. Go cannot directly assign a field on a struct
stored by value in a map. Tagex processes a copy of the entry and puts
it back when processing of that entry finishes.

Suppose `Rows["a"].Name` starts as `"  ab  "` and the chain trims it
before enforcing the three-byte minimum. The [map test](../chain_test.go)
checks what the caller sees after the rejection.

| Call | Stored name | Why |
| --- | --- | --- |
| `ProcessStruct` | `"  ab  "` | The walk exits before storing the failing entry. |
| `ProcessStructAll` | `"ab"` | The walk records the error, finishes the entry and stores the copy. |

This difference concerns a struct stored by value. Copies containing
pointers can still change the data those pointers refer to.

For an all-or-nothing update, process an independent copy and publish it
only on success. A shallow copy can still share references with the original.
External effects of handlers and hooks remain the application's responsibility.
