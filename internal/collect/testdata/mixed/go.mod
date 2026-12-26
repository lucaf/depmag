module example.com/mx

go 1.24

require (
	corp.example/e v1.0.0
	corp.example/g v1.0.0
	corp.example/h v1.0.0
	corp.example/k v1.0.0
	corp.example/m v1.0.0
	corp.example/n v1.0.0
	example.com/mx/tools v0.0.0
)

replace example.com/mx/tools => ./tools
