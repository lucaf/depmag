module corp.example/svc

go 1.24

require (
	corp.example/libs/kit v0.0.0
	corp.example/libs/wire v0.0.0
	corp.example/platform v1.3.0
	github.com/upstream/lib v1.4.0
)

replace (
	corp.example/libs/kit => ./libs/kit
	corp.example/libs/wire => ./libs/wire
	github.com/upstream/lib => ./third_party/lib
)
