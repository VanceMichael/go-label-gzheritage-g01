package domain

import (
	"fmt"
	"strings"
)

type Transition struct {
	From, To string
	Reason   string
	Actor    string
}

func (t Transition) Validate(actor string) error {
	if strings.TrimSpace(t.From) == "" || strings.TrimSpace(t.To) == "" {
		return fmt.Errorf("%w: empty state", ErrInvalid)
	}
	if actor == "" {
		return fmt.Errorf("%w: actor required", ErrForbidden)
	}
	if t.From == t.To {
		return fmt.Errorf("%w: no-op state transition", ErrState)
	}
	return nil
}
func ValidateTransition(from, to, actor string, allowed map[string]map[string]bool) error {
	t := Transition{From: from, To: to, Actor: actor}
	if err := t.Validate(actor); err != nil {
		return err
	}
	if !allowed[from][to] {
		return fmt.Errorf("%w: %s -> %s", ErrState, from, to)
	}
	return nil
}
func NormalizeState(v string) string { return strings.ToLower(strings.TrimSpace(v)) }
func StateTerminal(v string) bool {
	switch NormalizeState(v) {
	case "archived", "returned", "cancelled", "closed", "completed":
		return true
	default:
		return false
	}
}
