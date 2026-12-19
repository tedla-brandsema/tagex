// Package tagex provides an extensible system for applying custom struct tags.
//
// Requires Go 1.22 or later.
//
// Tagex lets you define directives that evaluate or mutate field values based on
// tag metadata. A tag key (such as "check") identifies the tag, the directive
// name selects the handler, and directive parameters are mapped from tag args
// onto the directive's own struct fields via `param` tags.
//
// # Typical usage
//
//   - Create a Tag with NewTag.
//   - Implement a Directive[T] for the field type you want to handle.
//   - Register the directive with MustRegisterDirective (or RegisterDirective,
//     which returns an error instead of panicking).
//   - Call ProcessStruct on a pointer to a struct to execute directives.
//   - To apply multiple tags in one pass, call tagex.ProcessStruct(data, tag1, tag2, ...).
//   - Use ProcessStructAll to collect every field failure (returned as errors.Join)
//     instead of stopping at the first.
//   - Chain several directives on one field by separating them with ';'
//     ("trim;length, min=2, max=100"): they run left to right, each MutMode result feeding
//     the next, and processing stops at the first failing segment.
//
// # Directive modes
//
//   - EvalMode ignores the value returned by Handle.
//   - MutMode writes the result back when Handle succeeds. A later error
//     does not roll back earlier writes.
//
// # Parameter conversion
//
//   - Parameters are read from the tag and assigned to `param`-tagged fields
//     on the directive.
//   - A parameter value may be single-quoted to hold ',', ';', '=', or
//     surrounding whitespace literally (pattern='\d{1,3}'); double an interior
//     quote (”) for a literal '.
//   - The default converters support string, int, int64, float64, and bool.
//   - Directives can override conversion by implementing ParamConverter.
//   - DefaultConvert exposes the built-in conversion for reuse as a fallback.
//   - ProcessParams exposes this parameter application logic for reuse.
//
// # Lifecycle hooks
//
//   - If the target value implements PreProcessor, Before is invoked before processing.
//   - If it implements SuccessPostProcessor, Success is invoked after successful processing.
//   - If the field walk fails, Failure receives its error. A failed Before
//     or Success hook does not trigger Failure.
//   - The hooks are independent of tag processing: invoke them on their own with
//     InvokePreProcessor, InvokeSuccessPostProcessor, and InvokeFailurePostProcessor.
//
// # Errors
//
//   - Failures are wrapped with ProcessError to capture stage, field path, directive,
//     and parameter context when available.
//   - Hook failures are wrapped in HookError.
//
// # Concurrency
//
//   - Once its directives are registered, a Tag is safe to share and to call
//     ProcessStruct on from multiple goroutines; Tagex binds parameters on a shallow
//     copy for each invocation. Synchronize any shared state behind references.
//   - RegisterDirective is the only mutating operation; register during setup,
//     before processing concurrently.
package tagex
