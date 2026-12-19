# Tagex architecture

Tagex is a single Go package for attaching typed operations to struct
fields. It separates discovery from behavior. A reflection-based walker
finds fields and reads metadata. Application code supplies the operations
that interpret those annotations, whether they check values, transform
them or do both in sequence.

Three objects have different lifetimes. A **Tag** holds a registry that
many calls can share. A **directive** handles one field at a time with
parameters specific to that invocation. The **root value** owns the data
being processed and any hooks around the entire operation.

## From tag to handler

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
State behind a shared pointer, slice or map still needs synchronization.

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

A call validates the input and holds read locks on the selected registries
through the walk and hooks. Register directives during setup. Registering
on a participating tag from a handler or hook would wait for the very
read lock the current call holds.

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

The outcome selects one post-processing hook. An error from `Success`
propagates to the caller without invoking `Failure`. The [hook reference](hooks.md)
also explains how to invoke hooks outside a walk.

## Mutation and recovery

`EvalMode` ignores the returned value. A successful `MutMode` writes it
back before the next segment reads the field. For example, trimming
`"  ab  "` before a three-byte minimum check makes the check fail.
Reversing the operations checks the padded string and leaves a two-byte
result. [Ordering the checks](directives.md#chaining-directives) changes
which value they evaluate. It cannot provide rollback.

Map entries have an extra write boundary. A struct stored by value in a
map is processed through an addressable copy. In the example above,
first-error processing exits before storing the failing entry back.
Accumulated processing records the error, finishes the entry and stores
the trimmed name. The [map test](../chain_test.go) checks both outcomes.

For an all-or-nothing update, process an independent copy and publish it
only on success. A shallow copy can still share references with the original.
External effects of handlers and hooks remain the application's responsibility.
