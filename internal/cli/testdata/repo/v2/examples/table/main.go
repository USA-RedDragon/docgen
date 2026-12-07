// Command table prints the states of a lamp as a Markdown table.
package main

import "fmt"

func main() {
	fmt.Println("| State | Meaning |")
	fmt.Println("|-------|---------|")
	fmt.Println("| off | The lamp is dark. |")
	fmt.Println("| on | The lamp is lit. |")
}
