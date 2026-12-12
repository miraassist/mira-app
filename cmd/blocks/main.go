// Command blocks writes the overview of Mira's building blocks,
// docs/building-blocks.md, from the code, the skills and the specs
// (docs/spec/building-blocks.md). Run it from the repository's root:
//
//	go run ./cmd/blocks
package main

import (
	"fmt"
	"os"
)

// File is where the overview goes.
const File = "docs/building-blocks.md"

func main() {
	out, err := Generate(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, "blocks:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(File, out, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "blocks: write", File+":", err)
		os.Exit(1)
	}
	fmt.Println("wrote", File)
}
