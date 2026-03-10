package main

import (
	"devtool/cmd"
	_ "devtool/internal/commands"
)

func main() {
	cmd.Execute()
}
