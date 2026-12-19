package main

import (
	"errors"
	"fmt"

	"github.com/tedla-brandsema/tagex"
)

type Positive struct{}

func (*Positive) Name() string              { return "positive" }
func (*Positive) Mode() tagex.DirectiveMode { return tagex.EvalMode }
func (*Positive) Handle(n int) (int, error) {
	if n < 1 {
		return n, fmt.Errorf("quantity must be positive, got %d", n)
	}
	return n, nil
}

type Item struct {
	Quantity int `check:"positive"`
}

type Order struct {
	Items []Item
}

func main() {
	check := tagex.NewTag("check")
	tagex.MustRegisterDirective(check, &Positive{})

	order := Order{Items: []Item{{Quantity: 0}, {Quantity: 3}, {Quantity: -2}}}
	err := check.ProcessStructAll(&order)
	if err == nil {
		fmt.Println("Order accepted")
		return
	}

	joined, ok := err.(interface{ Unwrap() []error })
	if !ok {
		fmt.Println(err)
		return
	}
	for _, failure := range joined.Unwrap() {
		var field *tagex.ProcessError
		if errors.As(failure, &field) {
			fmt.Printf("%s: %v\n", field.FieldPath, field.Cause)
		}
	}
}
