# Convert a list of integers

From the repository root, run `go run ./examples/custom-converter`.
The tag supplies `addends=1|2|3` as one string. The directive implements
`ParamConverter` to parse the list into a slice of integers. Its handler
adds those values to ten and writes back sixteen.

[Try an invalid addend](../../docs/cookbook.md#parse-a-list-of-numbers) or
[look up the converter contract](../../docs/parameters.md#custom-conversion-with-paramconverter).
