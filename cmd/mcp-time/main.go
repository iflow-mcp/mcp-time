package main

import (
	"log/slog"
	"os"
)

// Execute runs the root command.
func Execute() error {
	return cmd.Execute()
}

// main is the entry point of the application.
func main() {
	// Execute the root command and handle any errors.
	err := Execute()
	if err != nil {
		slog.Error("execution error", "error", err)
		os.Exit(1)
	}
}
