package main

import (
	"errors"
	"fmt"
)

// A refusal stops the command: nothing is written and the exit status is 2.
// It is named by its check and by the one condition within that check that
// failed, so a test can require that condition and no other. A finding, by
// contrast, is a discrepancy the command reports in findings.tsv and goes on
// from (FindingRow, reconcile.go); nothing is ever repaired around either.

// condError is a refusal, named by its check and condition.
type condError struct{ Check, Cond, Detail string }

func (e *condError) Error() string { return e.Check + "/" + e.Cond + ": " + e.Detail }

func refuse(check, cond, format string, a ...any) error {
	return &condError{check, cond, fmt.Sprintf(format, a...)}
}

// condOf is the condition an error names, "" for an error that names none.
func condOf(err error) string {
	var c *condError
	if errors.As(err, &c) {
		return c.Cond
	}
	return ""
}
