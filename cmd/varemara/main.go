// Command varemara is the compiler of the Varemara language (SPEC §16.1).
package main

import "os"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
