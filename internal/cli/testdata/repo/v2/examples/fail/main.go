// Command fail reads a config file that is not there.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("loading lamp.yaml")
	fmt.Fprintln(os.Stderr, "error: lamp.yaml: no such file")
	os.Exit(2)
}
