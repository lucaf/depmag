package main

import (
	"example.com/rw/dep"
	"example.com/rw/dep2"
	"example.com/rw/dep3"
	"example.com/rwout"
)

func main() { dep.D(); dep2.D(); dep3.D(); rwout.O() }
