# Normalize a username before checking its length

Run `go run ./examples/chained` from the repository root. The field tag
`clean:"trim;lower;maxlen, n=12"` selects three operations in order.
The first two change the username. The third checks the result.

The program prints `"ada"` and rejects `"thelongestusername"`.
The sample uses Go's `len`, so its limit is in bytes. All names here are
ASCII. [Change the order](../../docs/cookbook.md#normalize-a-name) to see
why a length check on the original input can reject a valid name.
