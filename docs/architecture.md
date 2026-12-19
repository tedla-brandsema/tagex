# Architecture · Who owns the decision?

Consider two imports that both trim usernames. One saves a record after
processing. The other only previews it. Both can register the same trim
directive. The destination struct decides what to do on success, so trimming
does not need to know about storage.

## From tag to handler

A **Tag** groups handlers under one key. Register them during setup.
For each exported field, Tagex looks for the supplied keys in call order.
A matching tag names one or more directives. Tagex resolves each name in
that tag's registry and binds its parameters for this invocation.

A **directive** owns the operation on one field. An evaluation can reject a
value. A mutation can change what the next directive sees. The choice of
mode explains why the [range example](quick-start.md) leaves five doors
intact while the [normalization recipe](cookbook.md#normalize-a-name) changes a name.

The **input struct** owns the optional hooks. They surround the whole field
walk, including nested values. A caller that passes multiple tags still gets
one hook cycle. This lets a single success action depend on all selected rules.

## Execution order

![After input checks, Before may exit early. Field processing selects either Failure or Success. Neither post-processing hook invokes the other.](assets/lifecycle.svg)

Follow a five-door car through the diagram. With a maximum of four,
field processing fails. A failure hook can record why. If the car had
already failed its own precondition in Before, the range handler and both
post-processing hooks would have been skipped.

A success hook can itself fail. For example, a write to storage might fail
after every field passed. Check the returned error even when the fields
are valid. The [hook reference](hooks.md#hook-order) covers each return path.

## Mutation and recovery

Writes happen during the walk. A later error does not undo earlier changes.
When the caller needs an all-or-nothing update, process an independent
copy and publish it only on success. A shallow struct copy can still share
maps, slices or pointers with the original.

For independent checks across a form, consider [collecting field errors](errors.md#collecting-every-error).
For transformations that depend on earlier results, review the
[chain rules](directives.md#chaining-directives) first.
