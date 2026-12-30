package main

import (
	"fmt"
	"os"

	"github.com/Raccoonerd/mini-docker/internal/api"
	"github.com/Raccoonerd/mini-docker/internal/container"
)

func main() {
	if len(os.Args) < 2 || (len(os.Args) < 3 && os.Args[1] != "serve") {
		fmt.Fprintln(os.Stderr,
			"usage: \tminidocker run <command> [args]\n"+"\tminidocker serve")
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "run":
		err = container.Run(os.Args[2], os.Args[3:])
	case "child":
		err = container.Child(os.Args[2], os.Args[3], os.Args[4:])
	case "serve":
		err = api.Serve()
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
