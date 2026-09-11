package app_test

import (
	"testing"

	"corp.example/aaa"
	"corp.example/both"
	"corp.example/both/testkit"
	"corp.example/only"
	"corp.example/x"
	"example.com/tm/app"
)

func TestExternal(t *testing.T) {
	aaa.F()
	both.F()
	testkit.F()
	only.F()
	x.F()
	app.F()
}
