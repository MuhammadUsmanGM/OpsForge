package main

import (
	"github.com/MuhammadUsmanGM/OpsForge/cmd"
	_ "github.com/MuhammadUsmanGM/OpsForge/internal/commands"
)

func main() {
	cmd.Execute()
}
