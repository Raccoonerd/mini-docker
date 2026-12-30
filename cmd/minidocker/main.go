package main

import (
	"fmt"
	"os"

	"github.com/Raccoonerd/mini-docker/internal/container"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: minidocker run <command> [args]")
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "run":
		err = container.Run(os.Args[2], os.Args[3:])
	case "child":
		err = container.Child(os.Args[2], os.Args[3], os.Args[4:])
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
