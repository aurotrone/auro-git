package main

import (
	"context"
	"fmt"
	"os"

	cli "github.com/aurotrone/auro-git/internal/cli/praefect"
)

func main() {
	if err := cli.NewApp().Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
