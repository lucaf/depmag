package app_test

import (
	"testing"

	"corp.example/x"
	"corp.example/y"
	"example.com/lt2/app"
)

func TestExternal(t *testing.T) { x.F(); y.F(); app.F() }
