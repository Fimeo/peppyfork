package actions

import "fmt"

// Refusal is a business rule saying no (a full class, an empty stock), which the team sees as a
// message rather than as a failure...
type Refusal struct{ Message string }

func (e Refusal) Error() string { return e.Message }

func refuse(format string, args ...any) error {
	return Refusal{Message: fmt.Sprintf(format, args...)}
}
