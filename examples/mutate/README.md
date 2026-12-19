# Clamp a volume setting

From the repository root, run `go run ./examples/mutate`.
The program receives a volume of 250. The tag sets a maximum of 100.
The handler returns 100 and `MutMode` writes it back to the field.

[Try a negative value](../../docs/cookbook.md#clamp-a-value-to-a-fixed-range)
or [compare the two modes](../../docs/directives.md#evalmode-vs-mutmode).
