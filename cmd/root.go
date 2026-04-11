package cmd

import (
	"flag"
	"fmt"
	"os"
	"sort"
)

type Command struct {
	Name        string
	Description string
	Usage       string
	Run         func(args []string) error
}

var commands = map[string]*Command{}

func Register(c *Command) {
	commands[c.Name] = c
}

func Execute() {
	if len(os.Args) < 2 {
		printHelp()
		os.Exit(0)
	}

	name := os.Args[1]

	if name == "help" || name == "--help" || name == "-h" {
		printHelp()
		os.Exit(0)
	}

	c, ok := commands[name]
	if !ok {
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", name)
		printHelp()
		os.Exit(1)
	}

	if err := c.Run(os.Args[2:]); err != nil {
		if err == flag.ErrHelp {
			os.Exit(0)
		}
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Println("devtool - DevOps CLI Toolkit")
	fmt.Println()
	fmt.Println("Usage: devtool <command> [arguments]")
	fmt.Println()
	fmt.Println("Commands:")
	names := make([]string, 0, len(commands))
	for name := range commands {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		fmt.Printf("  %-15s %s\n", name, commands[name].Description)
	}
	fmt.Println()
	fmt.Println("Use \"devtool <command> --help\" for more information about a command.")
}

// CommandCount returns the number of registered commands.
func CommandCount() int {
	return len(commands)
}
