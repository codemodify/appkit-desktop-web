package main

import (
	"os"

	"github.com/codemodify/appkit-desktop-web/pkg"
)

func main() {
	os.Exit(pkg.RunCLI(os.Args))
}