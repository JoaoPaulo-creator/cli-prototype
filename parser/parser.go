package parser

import (
	"fmt"
)

type ArgNode struct {
	Type     string
	Value    string
	Children []*ArgNode
}

func BuildParseTree(args []string) *ArgNode {
	if len(args) == 0 {
		return nil
	}

	root := &ArgNode{Type: "program", Value: "utils"}

	var currentCommand *ArgNode
	var currentSub *ArgNode

	for i := range len(args) {
		arg := args[i]

		switch arg {
		case "dev", "uat":
			cmdNode := &ArgNode{Type: "command", Value: arg}
			root.Children = append(root.Children, cmdNode)
			currentCommand = cmdNode

		case "filter", "map":
			if currentCommand == nil {
				fmt.Println("error: subcommand with no command")
				continue
			}
			subNode := &ArgNode{Type: "subcommand", Value: arg}
			currentCommand.Children = append(currentCommand.Children, subNode)
			currentSub = subNode

		case "--assets", "--agreements", "--ag":
			flagNode := &ArgNode{Type: "flag", Value: arg}
			if currentSub != nil {
				currentSub.Children = append(currentSub.Children, flagNode)
			} else if currentCommand != nil {
				currentCommand.Children = append(currentCommand.Children, flagNode)
			} else {
				root.Children = append(root.Children, flagNode)
			}

		case "--cpf", "--id":
			optNode := &ArgNode{Type: "option", Value: arg}
			if currentSub != nil {
				currentSub.Children = append(currentSub.Children, optNode)
			} else if currentCommand != nil {
				currentCommand.Children = append(currentCommand.Children, optNode)
			} else {
				root.Children = append(root.Children, optNode)
			}

		case "nt":
			if currentCommand == nil {
				fmt.Println("error: subcommand with no command")
				continue
			}
			subNode := &ArgNode{Type: "subcommand", Value: arg}
			currentCommand.Children = append(currentCommand.Children, subNode)
			currentSub = subNode

		case "--nt":
			optNode := &ArgNode{Type: "option", Value: arg}
			if currentSub != nil {
				currentSub.Children = append(currentSub.Children, optNode)
			} else if currentCommand != nil {
				currentCommand.Children = append(currentCommand.Children, optNode)
			} else {
				root.Children = append(root.Children, optNode)
			}

		default:
			fmt.Printf("Unrecognized argument: %s\n", arg)
		}
	}

	return root
}

func PrintTree(node *ArgNode, ident string) {
	fmt.Printf("%s%s: %s\n", ident, node.Type, node.Value)
	for _, child := range node.Children {
		PrintTree(child, ident+" ")
	}
}

func Traverse(node *ArgNode, visit func(*ArgNode)) {
	if node == nil {
		return
	}
	visit(node) // visit the current node
	for _, child := range node.Children {
		Traverse(child, visit) // recursively visit children
	}
}

func TraverseBreadthFirst(root *ArgNode, visit func(*ArgNode)) {
	if root == nil {
		return
	}
	queue := []*ArgNode{root}

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		visit(node)
		queue = append(queue, node.Children...)
	}
}
