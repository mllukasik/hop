// hop - Handy Operations Picker.
package main

import (
	"os"

	"github.com/mllukasik/hop/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
