package commands

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"text/template"

	"github.com/MuhammadUsmanGM/OpsForge/cmd"
)

func init() {
	cmd.Register(&cmd.Command{
		Name:        "completion",
		Description: "Generate shell completion script",
		Usage:       "devtool completion [flags] <shell>",
		Run:         runCompletion,
	})
}

func runCompletion(args []string) error {
	fs := flag.NewFlagSet("completion", flag.ContinueOnError)
	output := fs.String("output", "", "Output file path (default: stdout)")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("shell is required\nUsage: %s", "devtool completion [flags] <shell>")
	}

	shell := strings.ToLower(fs.Arg(0))

	var script string
	var err error

	switch shell {
	case "bash":
		script, err = generateBashCompletion()
	case "zsh":
		script, err = generateZshCompletion()
	case "fish":
		script, err = generateFishCompletion()
	default:
		return fmt.Errorf("unsupported shell %q, supported: bash, zsh, fish", shell)
	}

	if err != nil {
		return fmt.Errorf("generating completion: %w", err)
	}

	if *output != "" {
		if err := os.WriteFile(*output, []byte(script), 0644); err != nil {
			return fmt.Errorf("writing completion file: %w", err)
		}
		fmt.Printf("Completion script written to: %s\n", *output)
		fmt.Println("To install:")
		switch shell {
		case "bash":
			fmt.Printf("  source %s\n", *output)
			fmt.Printf("  echo 'source %s' >> ~/.bashrc\n", *output)
		case "zsh":
			fmt.Printf("  echo 'source %s' >> ~/.zshrc\n", *output)
		case "fish":
			fmt.Printf("  cp %s ~/.config/fish/completions/devtool.fish\n", *output)
		}
		return nil
	}

	fmt.Print(script)
	return nil
}

func generateBashCompletion() (string, error) {
	tmpl := `#!/usr/bin/env bash
# DevTool CLI bash completion
# Source with: source <(devtool completion bash)

_devtool_completions() {
    local cur="${COMP_WORDS[COMP_CWORD]}"
    local commands={{.Commands}}
    
    if [[ ${COMP_CWORD} -eq 1 ]]; then
        COMPREPLY=($(compgen -W "${commands}" -- "${cur}"))
    else
        COMPREPLY=()
    fi
}

complete -F _devtool_completions devtool
`
	t, err := template.New("bash").Parse(tmpl)
	if err != nil {
		return "", err
	}

	var buf strings.Builder
	if err := t.Execute(&buf, map[string]string{
		"Commands": strings.Join(getCommandList(), " "),
	}); err != nil {
		return "", err
	}

	return buf.String(), nil
}

func generateZshCompletion() (string, error) {
	tmpl := `#compdef devtool
# DevTool CLI zsh completion

_devtool() {
    local -a commands
    commands=(
        {{range .Commands}}'{{.}}'
        {{end}}
    )
    
    _describe 'command' commands
}

# Add flags
_devtool

compdef _devtool devtool
`
	t, err := template.New("zsh").Parse(tmpl)
	if err != nil {
		return "", err
	}

	var buf strings.Builder
	if err := t.Execute(&buf, map[string][]string{
		"Commands": getCommandList(),
	}); err != nil {
		return "", err
	}

	return buf.String(), nil
}

func generateFishCompletion() (string, error) {
	tmpl := `# DevTool CLI fish completion

complete -c devtool -n "__fish_use_subcommand" {{range .Commands}}-a "{{.}}" {{end}}
`
	t, err := template.New("fish").Parse(tmpl)
	if err != nil {
		return "", err
	}

	var buf strings.Builder
	if err := t.Execute(&buf, map[string][]string{
		"Commands": getCommandList(),
	}); err != nil {
		return "", err
	}

	return buf.String(), nil
}

func getCommandList() []string {
	// Known commands - matches what's registered
	return []string{
		"http-test",
		"load-test",
		"monitor",
		"port-scan",
		"cert-expiry",
		"dns-check",
		"docker-health",
		"version",
		"completion",
	}
}
