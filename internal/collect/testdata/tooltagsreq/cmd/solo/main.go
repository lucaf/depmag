// ADR-0018's fixture for the command that reads the tool tags. Its go.mod
// requires a module that is in no module cache and that this target does not
// reach, and it has no vendor directory. So the load succeeds offline, and a
// command that reads the whole module graph, `go list -m all`, fails.
package main

import "example.com/tooltagsreq/own"

func main() { own.F() }
