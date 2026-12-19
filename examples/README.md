# Tagex examples

Each folder contains a complete Go program. From the repository root
(the folder containing `go.mod` and `examples`), run the command for
the example you want. Use Go 1.22 or newer.

| Goal | Command | What to look for |
| --- | --- | --- |
| [Check a door count](../docs/quick-start.md) | `go run ./examples/validate` | Four passes and five is flagged for review. |
| [Clean a username](../docs/cookbook.md#normalize-a-name) | `go run ./examples/chained` | The length check sees the cleaned name. |
| [Keep punctuation in a label](../docs/cookbook.md#keep-punctuation-in-a-parameter) | `go run ./examples/quote` | The label keeps its separators and final space. |
| [Choose a worker cap](../docs/cookbook.md#limit-a-setting) | `go run ./examples/policy` | Only valid jobs reach the queue hook. |
| [Read a list of numbers](../docs/cookbook.md#parse-a-list-of-numbers) | `go run ./examples/custom-converter` | The count increases from ten to sixteen. |
| [Clamp a volume setting](../docs/cookbook.md#clamp-a-value-to-a-fixed-range) | `go run ./examples/mutate` | The setting becomes one hundred. |
| [Report item errors together](../docs/cookbook.md#report-several-invalid-items) | `go run ./examples/report` | Two messages identify different slice indices. |

If you're starting without a checkout, [prepare a module](../docs/quick-start.md#prepare-a-working-folder)
and follow the linked guide. For the library's exported functions, see the
[API reference](../docs/reference.md).
