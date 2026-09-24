module example.com/rw

go 1.24

require (
	example.com/rw/dep v0.0.0
	example.com/rw/dep2 v0.0.0
	example.com/rw/dep3 v0.0.0
	example.com/rwout v0.0.0
)

// Both directory-replacement shapes of §8.4's `replace`: directories inside
// the analysis root, displayed as a relative path, and one outside it, whose
// path canonical output withholds (§9.4). dep2 and dep3 are spelled so that
// the path as written is not the displayed one: `rel_dir` is the directory,
// not the go.mod text with its `./` trimmed.
replace example.com/rw/dep => ./dep

replace example.com/rw/dep2 => ./x/../dep2

replace example.com/rw/dep3 => ./dep3/

replace example.com/rwout => ../outside
