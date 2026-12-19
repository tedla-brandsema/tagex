# Check a value without replacing it

From the repository root, run `go run ./examples/validate`.
The catalog accepts door counts from two to four. The four-door listing
passes. The five-door listing fails and retains its original count.

The [Quickstart](../../docs/quick-start.md) explains how the tag supplies
the limits. [Errors](../../docs/errors.md) shows how to identify a rejected
value in your application.
