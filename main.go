package main

import (
	"cli/parser"
	"fmt"
	"os"
)

func main() {
	arguments := os.Args

	tree := parser.BuildParseTree(arguments[1:])

	parser.Traverse(tree, func(n *parser.ArgNode) {
		fmt.Printf("%s: %s\n", n.Type, n.Value)
	})

	parser.PrintTree(tree, " | ")

	parser.TraverseBreadthFirst(tree, func(n *parser.ArgNode) {
		fmt.Printf("Level visit: %s -> %s\n", n.Type, n.Value)
	})

}
