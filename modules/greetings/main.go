package greetings

import (
	"fmt"
	"strings"
)

type Greetings struct {
	Style Style
}

func New(
	// +default=NORMAL
	style Style,
) *Greetings {
	return &Greetings{
		Style: style,
	}
}

func (m *Greetings) Hello(name string) string {
	if m.Style == Loud {
		return fmt.Sprintf("HELLO %s!", strings.ToUpper(name))
	} else {
		return fmt.Sprintf("Hello %s", name)
	}
}

type Style string

const (
	Normal Style = "NORMAL"
	Loud   Style = "LOUD"
)
