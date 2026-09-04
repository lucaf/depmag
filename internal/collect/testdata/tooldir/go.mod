module example.com/tooled

go 1.24

require example.com/toolmod v0.0.0

replace example.com/toolmod => ./toolmod

tool example.com/toolmod/cmd/toolbin
