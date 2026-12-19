package tagex_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/tedla-brandsema/tagex"
)

type traceRecord struct {
	Value int `check:"visit"`
	fail  string
	calls []string
	cause error
}

func (r *traceRecord) step(name string) error {
	r.calls = append(r.calls, name)
	if r.fail == name {
		return errors.New(name)
	}
	return nil
}
func (r *traceRecord) Before() error             { return r.step("before") }
func (r *traceRecord) Success() error            { return r.step("success") }
func (r *traceRecord) Failure(cause error) error { r.cause = cause; return r.step("failure") }

type visit struct{ record *traceRecord }

func (*visit) Name() string                { return "visit" }
func (*visit) Mode() tagex.DirectiveMode   { return tagex.EvalMode }
func (v *visit) Handle(n int) (int, error) { return n, v.record.step("field") }

func TestDocumentedLifecycle(t *testing.T) {
	for _, tc := range []struct{ fail, order string }{
		{"", "before field success"},
		{"before", "before"},
		{"field", "before field failure"},
		{"success", "before field success"},
	} {
		r := &traceRecord{fail: tc.fail}
		tag := tagex.NewTag("check")
		tagex.MustRegisterDirective(tag, &visit{r})
		err := tag.ProcessStruct(r)
		if strings.Join(r.calls, " ") != tc.order || (err != nil) != (tc.fail != "") {
			t.Errorf("failure at %q: calls %v, error %v", tc.fail, r.calls, err)
		}
		if tc.fail == "field" && (r.cause == nil || err != r.cause) {
			t.Error("original error must reach hook and caller")
		}
	}
}
