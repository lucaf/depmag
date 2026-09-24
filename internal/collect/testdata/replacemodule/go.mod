module example.com/rm

go 1.24

require example.com/a v1.0.0

// A module replacement, §8.4's other `replace` shape, resolved offline from
// vendor/: `path` and `version` set, the directory fields null.
replace example.com/a v1.0.0 => example.com/b v1.2.0
