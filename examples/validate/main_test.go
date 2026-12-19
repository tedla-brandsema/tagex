package main

import (
	"errors"
	"testing"

	"github.com/tedla-brandsema/tagex"
)

func Example() {
	main()
	// Output:
	// Citroën 2CV passed
	// VW Golf failed: tag "check" error: directive processing field "Doors" directive "range": value 5 out of range [2, 4]
}

func TestDoorRange(t *testing.T) {
	tag := tagex.NewTag("check")
	tagex.MustRegisterDirective(tag, &RangeDirective{})
	for _, doors := range []int{2, 4, 5} {
		car := Car{Doors: doors}
		err := tag.ProcessStruct(&car)
		if car.Doors != doors {
			t.Fatal("evaluation changed the input")
		}
		if doors <= 4 {
			if err != nil {
				t.Fatal(err)
			}
			continue
		}
		var te *tagex.TagError
		var pe *tagex.ProcessError
		var he *tagex.HandleError
		if !errors.As(err, &te) || te.TagKey != "check" || !errors.As(err, &pe) || pe.FieldPath != "Doors" || pe.Directive != "range" || !errors.As(err, &he) {
			t.Fatalf("expected range rejection for Doors, got %v", err)
		}
	}
}
