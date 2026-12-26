package main

import (
	"fmt"
	"os"

	"github.com/gleanse/devden/internal/config"
	"github.com/gleanse/devden/internal/welcome"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "devden:", err)
		os.Exit(1)
	}
	welcome.Show(cfg)
}
