package main

import (
	"os"

	"belay/trace"
)

func main() {
	tree := trace.SampleTree()
	trace.RenderTree(os.Stdout, tree)
}
