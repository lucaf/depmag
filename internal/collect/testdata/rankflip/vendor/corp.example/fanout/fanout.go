package fanout

import (
	"corp.example/s1"
	"corp.example/s2"
)

func F() { s1.F(); s2.F() }
