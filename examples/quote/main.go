package main

import (
	"fmt"

	"github.com/tedla-brandsema/tagex"
)

type Prefix struct {
	With string `param:"with"`
}

func (*Prefix) Name() string              { return "prefix" }
func (*Prefix) Mode() tagex.DirectiveMode { return tagex.MutMode }
func (p *Prefix) Handle(s string) (string, error) {
	return p.With + s, nil
}

type Ticket struct {
	Title string `render:"prefix, with='[ops, eu; urgent] '"`
}

func main() {
	render := tagex.NewTag("render")
	tagex.MustRegisterDirective(render, &Prefix{})

	ticket := Ticket{Title: "Restart worker"}
	if err := render.ProcessStruct(&ticket); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(ticket.Title)
}
