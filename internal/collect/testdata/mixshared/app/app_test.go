package app_test

import (
	"testing"

	"corp.example/y"
	"corp.example/z"
)

func TestExternal(t *testing.T) { y.F(); z.F() }
