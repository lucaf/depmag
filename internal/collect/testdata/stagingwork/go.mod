module example.com/stw

go 1.24

require (
	corp.example/auth v1.0.0
	example.com/stw/api v0.0.0
	example.com/stw/client v0.0.0
	example.com/stw/machinery v0.0.0
	example.com/stw/util v0.0.0
)

replace (
	example.com/stw/api => ./staging/src/example.com/stw/api
	example.com/stw/client => ./staging/src/example.com/stw/client
	example.com/stw/machinery => ./staging/src/example.com/stw/machinery
	example.com/stw/util => ./staging/src/example.com/stw/util
)
