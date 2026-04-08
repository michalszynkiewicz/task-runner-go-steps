package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "run":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: task-runner run <workflow.yaml>")
			os.Exit(1)
		}
		err = cmdWASMRun(os.Args[2])
	case "build":
		err = cmdWASMBuild(os.Args[2:])
	case "init-step":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: task-runner init-step <step-dir>")
			os.Exit(1)
		}
		err = initStep(os.Args[2])
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		usage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: task-runner <run|build|init-step> <args>")
}
