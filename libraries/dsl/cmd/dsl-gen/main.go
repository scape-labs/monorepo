// dsl-gen batch-runs the dsl compiler over every service.yaml in a tree and
// emits the resulting Kubernetes manifests to stdout or a directory.
//
// TODO: forward to the dsl CLI (`dsl apply --dry-run --batch`).
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "dsl-gen: stub — not implemented")
	os.Exit(1)
}
