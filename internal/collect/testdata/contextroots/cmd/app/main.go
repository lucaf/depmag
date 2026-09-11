// Direct roots that exist only under a non-default build context, each through
// a package whose path is not its module's:
//
//	main_test.go  -> corp.example/t/sub -> corp.example/u   --tests=include
//	gated.go      -> corp.example/g/sub                     --tags=gated
//	app_linux.go  -> corp.example/l/sub                     --goos=linux
//	nocgo.go      -> corp.example/n/sub                     --cgo=0
//
// corp.example/u has a package at its own path, so it is both a reachable
// module and a reachable package: `who` refuses it as ambiguous and `impact`
// redirects it with a kind flag. Under --tests=include, then, each command the
// tool prints for a subject here - impact's redirect to the root module,
// impact's `who` hint, who's direct-root note and who's ambiguity lines -
// names something reachable only in that context, and run without the context
// it exits 2. This fixture is what cmd/depmag's
// TestEveryPrintedCommandRunsAsPromised needs to catch a command that drops
// the context.
package main

func main() {}
