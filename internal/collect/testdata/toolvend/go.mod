module example.com/toolvend

go 1.24

require (
	corp.example/auth v1.0.0
	example.com/toolmod v0.0.0
)

replace example.com/toolmod => ./toolmod

tool example.com/toolmod/cmd/toolbin
