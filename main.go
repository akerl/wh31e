// wh31e pulls metrics from hygrometer sensors
package main

import (
	"fmt"
	"os"

	"github.com/akerl/wh31e/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
