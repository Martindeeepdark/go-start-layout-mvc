package biz

import "strings"

type Greeter struct{ prefix string }

func NewGreeter(prefix string) *Greeter { return &Greeter{prefix: prefix} }

func (g *Greeter) Greet(name string) (string, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", false
	}
	return g.prefix + ", " + name + "!", true
}
