// stagingwork is the workspace arm of §11's "staging-module monorepo", in the
// shape of the large repository the project's corpus pilot names: a root
// module and four staging modules under its prefix, example.com/stw/{api,
// client,machinery,util}, which reach the build both as go.work members and
// through the root's replace directives into ./staging/src. In workspace mode
// the staging modules are members, so without configuration every one is
// local, decided by workspace membership; stagingmono is the same shape
// through replace directives alone. The staging modules reach
// corp.example/auth, vendored by `go work vendor`. go 1.24 with a vendor/
// directory: vendor module mode, in a workspace.
package main

import "example.com/stw/client"

func main() { client.Do() }
