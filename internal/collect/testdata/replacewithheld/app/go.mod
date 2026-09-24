module example.com/rw

go 1.24

require (
	example.com/rw/dep v0.0.0
	example.com/rwout v0.0.0
)

// Both directory-replacement shapes of §8.4's `replace`: a directory inside
// the analysis root, displayed as a relative path, and one outside it, whose
// path canonical output withholds (§9.4).
replace example.com/rw/dep => ./dep

replace example.com/rwout => ../outside
