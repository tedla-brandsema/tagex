package docs_test

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/tedla-brandsema/tagex"
)

// Both directives accept an int64 field and a parameter called max.
// The registered parser determines which unit the argument must use.
type bound struct {
	name  string
	parse func(string) (int64, error)
	Max   int64 `param:"max"`
}

func (b *bound) Name() string            { return b.name }
func (*bound) Mode() tagex.DirectiveMode { return tagex.EvalMode }
func (b *bound) Handle(n int64) (int64, error) {
	if n > b.Max {
		return n, fmt.Errorf("%d exceeds %d", n, b.Max)
	}
	return n, nil
}

func (b *bound) ConvertParam(field reflect.StructField, dst reflect.Value, raw string) error {
	n, err := b.parse(raw)
	if err != nil {
		return tagex.NewConversionError(field, raw, b.name)
	}
	dst.SetInt(n)
	return nil
}

func bytesFromMiB(raw string) (int64, error) {
	digits, ok := strings.CutSuffix(raw, "MiB")
	if !ok {
		return 0, errors.New("expected MiB")
	}
	n, err := strconv.ParseUint(digits, 10, 43)
	return int64(n) << 20, err
}

func milliseconds(raw string) (int64, error) {
	d, err := time.ParseDuration(raw)
	if err != nil || d < 0 || d%time.Millisecond != 0 {
		return 0, errors.New("expected whole nonnegative milliseconds")
	}
	return d.Milliseconds(), nil
}

func TestUnits(t *testing.T) {
	tag := tagex.NewTag("check")
	tagex.MustRegisterDirective(tag, &bound{name: "bytes", parse: bytesFromMiB})
	tagex.MustRegisterDirective(tag, &bound{name: "duration", parse: milliseconds})

	type Request struct {
		Size    int64 `check:"bytes,max=10MiB"`
		Elapsed int64 `check:"duration,max=250ms"`
	}
	if err := tag.ProcessStruct(&Request{10 << 20, 250}); err != nil {
		t.Fatal(err)
	}
	for _, r := range []Request{{(10 << 20) + 1, 250}, {10 << 20, 251}} {
		var rejected *tagex.HandleError
		if err := tag.ProcessStruct(&r); !errors.As(err, &rejected) {
			t.Fatalf("%v: expected rejection, got %v", r, err)
		}
	}
	var swapped struct {
		Size    int64 `check:"bytes,max=250ms"`
		Elapsed int64 `check:"duration,max=10MiB"`
	}
	err := tag.ProcessStructAll(&swapped)
	joined, ok := err.(interface{ Unwrap() []error })
	if !ok || len(joined.Unwrap()) != 2 {
		t.Fatalf("expected two unit errors, got %v", err)
	}
	for _, e := range joined.Unwrap() {
		var conversion *tagex.ConversionError
		if !errors.As(e, &conversion) {
			t.Fatalf("expected conversion error, got %v", e)
		}
	}
}
