// newtoolchain's go.mod requires go 1.99, newer than every toolchain this
// project is checked with, so analysing it would need a toolchain switch
// that the offline contract forbids: §11 "`go.mod` requiring a newer
// toolchain", no toolchain download under GOTOOLCHAIN=local (§9.2).
package main

func main() {}
