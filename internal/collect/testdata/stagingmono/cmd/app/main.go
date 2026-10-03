// stagingmono is §11's "staging-module monorepo": a root module and four
// staging modules under its prefix, example.com/stg/{api,client,machinery,
// util}, each its own module replaced into ./staging/src as a large
// repository publishes the libraries it develops in-tree. They own no
// matched package, and each is replaced by a directory, which §4.3 ranks
// before its placeholder version, so without configuration every one is
// local, decided by the replacement; the staging modules reach
// corp.example/auth, vendored
// here, so what the target's surface is depends on classifying them. go 1.24
// with a vendor/ directory: vendor module mode.
package main

import "example.com/stg/client"

func main() { client.Do() }
