module example.com/forkuser

go 1.24

require github.com/upstream/lib v1.4.0

replace github.com/upstream/lib => ./third_party/lib
