package main

import (
	"corp.example/auth"
	"corp.example/auth/jwt"
)

func main() { auth.Check(); jwt.Sign() }
