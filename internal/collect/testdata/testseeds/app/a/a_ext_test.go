package a_test

import (
	"testing"

	"example.com/app/b"
	"example.com/sib/s"
)

func TestExternal(t *testing.T) {
	b.F()
	s.F()
}
