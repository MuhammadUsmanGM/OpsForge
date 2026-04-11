package commands

import (
	"fmt"
	"runtime"

	"github.com/MuhammadUsmanGM/OpsForge/cmd"
	"github.com/MuhammadUsmanGM/OpsForge/internal/terminal"
)

var (
	Version   = "1.0.0"
	BuildTime = "unknown"
)

func init() {
	cmd.Register(&cmd.Command{
		Name:        "version",
		Description: "Show version information",
		Usage:       "devtool version",
		Run:         runVersion,
	})
}

func runVersion(args []string) error {
	fmt.Println(terminal.Bold("DevTool - DevOps CLI Toolkit"))
	fmt.Println()
	fmt.Printf("  Version:  %s\n", terminal.Success(fmt.Sprintf("v%s", Version)))
	fmt.Printf("  Go:       %s\n", runtime.Version())
	fmt.Printf("  OS/Arch:  %s/%s\n", runtime.GOOS, runtime.GOARCH)
	if BuildTime != "unknown" {
		fmt.Printf("  Built:    %s\n", BuildTime)
	}
	fmt.Println()
	fmt.Printf("  Commands: %d registered\n", cmd.CommandCount())
	return nil
}
