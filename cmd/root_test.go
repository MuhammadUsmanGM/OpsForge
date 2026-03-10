package cmd

import "testing"

func TestRegisterAddsCommand(t *testing.T) {
	// Clear registry for isolated test
	original := make(map[string]*Command)
	for k, v := range commands {
		original[k] = v
	}
	defer func() {
		commands = original
	}()
	commands = map[string]*Command{}

	c := &Command{
		Name:        "test-cmd",
		Description: "A test command",
		Run:         func(args []string) error { return nil },
	}
	Register(c)

	if _, ok := commands["test-cmd"]; !ok {
		t.Fatal("expected command 'test-cmd' to be registered")
	}
}

func TestRegisterMultipleCommands(t *testing.T) {
	original := make(map[string]*Command)
	for k, v := range commands {
		original[k] = v
	}
	defer func() {
		commands = original
	}()
	commands = map[string]*Command{}

	Register(&Command{Name: "cmd-a", Description: "A"})
	Register(&Command{Name: "cmd-b", Description: "B"})
	Register(&Command{Name: "cmd-c", Description: "C"})

	if len(commands) != 3 {
		t.Fatalf("expected 3 commands, got %d", len(commands))
	}
	for _, name := range []string{"cmd-a", "cmd-b", "cmd-c"} {
		if _, ok := commands[name]; !ok {
			t.Errorf("expected command %q to be registered", name)
		}
	}
}
