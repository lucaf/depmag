//go:build fips140v1.0

package main

import "corp.example/frozen"

func init() { frozen.F() }
