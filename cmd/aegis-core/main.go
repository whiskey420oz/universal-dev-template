// Command aegis-core is the FreshStart Aegis Core composition root.
//
// M0 scaffold only: the Phase-3 stub demo (parsers -> normalization ->
// repository -> correlation -> promotion -> incident -> report) is ported in
// M1-M3. Behaviour lives behind internal/ packages; this file stays a thin
// composition root (RULES A1-A3, ADR-0012).
package main

import (
	"fmt"
	"io"
	"os"
)

// run is the testable entrypoint; main wires it to stdout and exits.
func run(stdout io.Writer) int {
	if _, err := fmt.Fprintln(stdout, "aegis-core: Go scaffold (M0) — port in progress"); err != nil {
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Stdout))
}
