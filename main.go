package main

import (
	"fmt"
	"os"

	"belaydevice/trace"
)

func main() {
	var tree *trace.Node
	var err error

	switch {
	case len(os.Args) >= 2:
		tree, err = trace.ReadFile(os.Args[1])
	default:
		tree = trace.SampleTree()
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "belay: %v\n", err)
		os.Exit(1)
	}

	trace.RenderTree(os.Stdout, tree)
}
