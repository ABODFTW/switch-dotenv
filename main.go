package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	stateFile = ".env.active"
	envPrefix = ".env."
)

func main() {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// No arguments: list environments by default
	if len(os.Args) < 2 {
		if err := cmdList(dir); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	cmd := os.Args[1]
	switch cmd {
	case "list":
		if err := cmdList(dir); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "current":
		if err := cmdCurrent(dir); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "use":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Error: missing environment name")
			fmt.Fprintln(os.Stderr, "Usage: switch-dotenv use <env>")
			os.Exit(1)
		}
		if err := cmdUse(dir, os.Args[2]); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "init":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Error: missing environment name")
			fmt.Fprintln(os.Stderr, "Usage: switch-dotenv init <env>")
			os.Exit(1)
		}
		if err := cmdInit(dir, os.Args[2]); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "help", "-h", "--help":
		printUsage()
	default:
		// Treat unknown commands as environment names (shortcut for 'use')
		if err := cmdUse(dir, cmd); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	}
}

func printUsage() {
	fmt.Println("Usage: switch-dotenv [command|env]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  <env>             Switch to the specified environment (shortcut)")
	fmt.Println("  list              List all available environments (default)")
	fmt.Println("  current           Show current active environment")
	fmt.Println("  use <env>         Switch to the specified environment")
	fmt.Println("  init <env>        Initialize state (set which env .env represents)")
	fmt.Println("  help              Show this help message")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  switch-dotenv             # List all environments")
	fmt.Println("  switch-dotenv dev         # Switch to 'dev' environment")
	fmt.Println("  switch-dotenv use prod    # Switch to 'prod' environment")
}

// listEnvs finds all .env.* files and extracts environment names
func listEnvs(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var envs []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasPrefix(name, envPrefix) && name != stateFile {
			envName := strings.TrimPrefix(name, envPrefix)
			if envName != "" {
				envs = append(envs, envName)
			}
		}
	}
	return envs, nil
}

// currentEnv reads the current environment from the state file
func currentEnv(dir string) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, stateFile))
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

// writeState writes the current environment to the state file
func writeState(dir, env string) error {
	return os.WriteFile(filepath.Join(dir, stateFile), []byte(env+"\n"), 0644)
}

// envFileExists checks if .env.<name> exists
func envFileExists(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, envPrefix+name))
	return err == nil
}

// dotEnvExists checks if .env exists
func dotEnvExists(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".env"))
	return err == nil
}

func cmdList(dir string) error {
	envs, err := listEnvs(dir)
	if err != nil {
		return err
	}

	current, err := currentEnv(dir)
	if err != nil {
		return err
	}

	if len(envs) == 0 && current == "" {
		fmt.Println("No environments found")
		return nil
	}

	// Show current env if active
	if current != "" {
		fmt.Printf("* %s (active)\n", current)
	}

	// Show available envs
	for _, env := range envs {
		fmt.Printf("  %s\n", env)
	}

	return nil
}

func cmdCurrent(dir string) error {
	current, err := currentEnv(dir)
	if err != nil {
		return err
	}

	if current == "" {
		// Check if .env exists without state
		if dotEnvExists(dir) {
			return fmt.Errorf("state not initialized. Run 'switch-dotenv init <env>' to set which environment .env represents")
		}
		fmt.Println("No environment active")
		return nil
	}

	fmt.Println(current)
	return nil
}

func cmdUse(dir, name string) error {
	current, err := currentEnv(dir)
	if err != nil {
		return err
	}

	// Check if state is initialized when .env exists
	if current == "" && dotEnvExists(dir) {
		return fmt.Errorf("state not initialized. Run 'switch-dotenv init <env>' to set which environment .env represents")
	}

	// Check if already on target env
	if current == name {
		fmt.Printf("Already on '%s'\n", name)
		return nil
	}

	// Check if target env file exists
	if !envFileExists(dir, name) {
		envs, _ := listEnvs(dir)
		if len(envs) == 0 {
			return fmt.Errorf("environment '%s' not found. No environments available", name)
		}
		return fmt.Errorf("environment '%s' not found. Available: %s", name, strings.Join(envs, ", "))
	}

	// Perform the switch
	dotEnvPath := filepath.Join(dir, ".env")
	targetPath := filepath.Join(dir, envPrefix+name)

	// If there's a current active env, restore .env back to its named form
	if current != "" {
		currentPath := filepath.Join(dir, envPrefix+current)
		if err := os.Rename(dotEnvPath, currentPath); err != nil {
			return fmt.Errorf("failed to restore current env: %v", err)
		}
	}

	// Rename target env to .env
	if err := os.Rename(targetPath, dotEnvPath); err != nil {
		return fmt.Errorf("failed to activate env: %v", err)
	}

	// Update state
	if err := writeState(dir, name); err != nil {
		return fmt.Errorf("failed to update state: %v", err)
	}

	fmt.Printf("Switched to '%s'\n", name)
	return nil
}

func cmdInit(dir, name string) error {
	current, err := currentEnv(dir)
	if err != nil {
		return err
	}

	if current != "" {
		return fmt.Errorf("already initialized with environment '%s'", current)
	}

	// If .env exists, we're declaring what it represents
	if dotEnvExists(dir) {
		// Verify there's no conflicting .env.<name> file
		if envFileExists(dir, name) {
			return fmt.Errorf("cannot init: both .env and .env.%s exist. Remove one first", name)
		}

		// Just set the state - .env already contains the right content
		if err := writeState(dir, name); err != nil {
			return fmt.Errorf("failed to write state: %v", err)
		}

		fmt.Printf("Initialized: .env is now tracked as '%s'\n", name)
		return nil
	}

	// No .env exists, try to activate the named env
	if !envFileExists(dir, name) {
		envs, _ := listEnvs(dir)
		if len(envs) == 0 {
			return fmt.Errorf("environment '%s' not found. No environments available", name)
		}
		return fmt.Errorf("environment '%s' not found. Available: %s", name, strings.Join(envs, ", "))
	}

	// Rename .env.<name> to .env
	targetPath := filepath.Join(dir, envPrefix+name)
	dotEnvPath := filepath.Join(dir, ".env")
	if err := os.Rename(targetPath, dotEnvPath); err != nil {
		return fmt.Errorf("failed to activate env: %v", err)
	}

	if err := writeState(dir, name); err != nil {
		return fmt.Errorf("failed to write state: %v", err)
	}

	fmt.Printf("Initialized and switched to '%s'\n", name)
	return nil
}
