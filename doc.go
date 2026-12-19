// Package tagex applies typed operations to Go struct fields selected by custom tags.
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
//   - Implement Directive[T] on a struct for the field type you want to handle.
//   - Register a pointer to it with MustRegisterDirective (or RegisterDirective,
//     which returns an error instead of panicking).
//   - Call ProcessStruct on a pointer to a struct to execute directives.
//   - To apply multiple tags in one pass, call tagex.ProcessStruct(data, tag1, tag2, ...).
//   - Use ProcessStructAll to collect field errors with errors.Join. Each
//     failing chain still stops. A structural error ends the entire walk.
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
//   - Single quotes preserve separators and surrounding whitespace in an
//     argument. For example, with='a,b' supplies one string. Inside a quoted
//     value use two single quotes for a literal apostrophe.
//   - Built-in conversion supports string, int, int64, float64 and bool.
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
//     ProcessStruct on from multiple goroutines. Tagex binds parameters on a shallow
//     copy for each invocation. Synchronize any shared state behind references.
//   - Finish registration during setup and leave the key and registered templates
//     unchanged while processing.
package tagex
