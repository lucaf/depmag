package lib

import (
	"testing"

	"example.org/ext"
	"example.org/tonly"
)

func TestF(t *testing.T) { ext.F(); tonly.F(); F() }
