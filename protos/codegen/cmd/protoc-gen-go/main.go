// protoc-gen-go is the platform's protoc plugin entry point.
//
// TODO: forward to google.golang.org/protobuf/cmd/protoc-gen-go with the
// platform's preferred flags (e.g. paths=source_relative, require_unimplemented_servers=warn).
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "protoc-gen-go: stub — not implemented")
	os.Exit(1)
}
