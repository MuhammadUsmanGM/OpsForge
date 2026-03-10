package commands

import (
	"fmt"
	"runtime"

	"devtool/cmd"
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
	fmt.Printf("devtool v%s\n", Version)
	fmt.Printf("Go:      %s\n", runtime.Version())
	fmt.Printf("OS/Arch: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	if BuildTime != "unknown" {
		fmt.Printf("Built:   %s\n", BuildTime)
	}
	return nil
}
