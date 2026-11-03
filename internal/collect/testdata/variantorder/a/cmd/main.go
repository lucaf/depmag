// ADR-0008 AC5's variantorder graph: variant identity, the merge of paths
// that print alike, and order, for `who --all-paths --tests=include
// --module ./a/... corp.example/z`.
//
//	a/cmd -> corp.example/x, example.com/vo/m
//	m -> example.com/vo/a/t, corp.example/z/a
//	a/t -> corp.example/z/b; a/t has an internal test file, and an external
//	       test, package t_test, that imports corp.example/x
//	x -> corp.example/w -> example.com/vo/m, zz.example/k
//	zz.example/k -> corp.example/z/b
//
// a/t's test rebuilds x, w and m. The base m is in F0, because a/cmd imports
// it; m [a/t.test] is not, since only w [a/t.test] imports it. So x's path
// through m [a/t.test] prints example.com/vo/m and is listed, while every
// route that re-enters F0 is not. x's two routes through zz.example/k, from x
// and from x [a/t.test], print alike and are listed once.
package main

import (
	_ "corp.example/x"
	_ "example.com/vo/m"
)

func main() {}
