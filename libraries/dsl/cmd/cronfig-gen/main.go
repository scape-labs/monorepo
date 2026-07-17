// cronfig-gen turns kit/cron.Config literals into JSON for the runtime cron
// registry.
//
// TODO: implement by walking the AST of a service binary, locating Config
// struct literals, and emitting one JSON document per cron job.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "cronfig-gen: stub — not implemented")
	os.Exit(1)
}
