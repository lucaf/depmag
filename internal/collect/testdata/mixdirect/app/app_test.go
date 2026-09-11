package app_test

import (
	"testing"

	"corp.example/e"
	"corp.example/y"
)

func TestExternal(t *testing.T) { e.F(); y.F() }
