module example.com/stg

go 1.24

require (
	corp.example/auth v1.0.0
	example.com/stg/api v0.0.0
	example.com/stg/client v0.0.0
	example.com/stg/machinery v0.0.0
	example.com/stg/util v0.0.0
)

replace (
	example.com/stg/api => ./staging/src/example.com/stg/api
	example.com/stg/client => ./staging/src/example.com/stg/client
	example.com/stg/machinery => ./staging/src/example.com/stg/machinery
	example.com/stg/util => ./staging/src/example.com/stg/util
)
