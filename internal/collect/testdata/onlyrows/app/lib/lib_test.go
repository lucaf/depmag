package lib_test

import (
	"testing"

	"corp.example/a"
	"corp.example/c"
	"example.com/or/tools"
)

func TestExternal(t *testing.T) { a.F(); c.F(); tools.F() }
