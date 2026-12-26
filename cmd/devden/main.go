package main

import (
	"fmt"
	"os"

	"github.com/gleanse/devden/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "devden:", err)
		os.Exit(1)
	}
	fmt.Printf("%+v\n", cfg)
}
