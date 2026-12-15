// Comando osamu: a CLI do Osamu e o runner que executa os agentes nesta máquina.
package main

import (
	"fmt"
	"os"

	"github.com/eduahcb/osamu/internal/cli"
)

func main() {
	if err := cli.Execute(os.Stdin, os.Stdout, os.Stderr, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
