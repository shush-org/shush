/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/patchware-org/shush/internal/git"
)

// initCmd represents the init command
var initCmd = &cobra.Command{
	Use:   "init [project-dir]",
	Short: "Initialize shush in the current project",
	Long: `Initializes shush in the current repository by creating the config file,
generating your local encryption keys, and preparing the secrets environment.

Run this once per project to begin managing secrets with shush.`,
	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		// Get project directory
		projectDir := "."
		if len(args) > 0 {
			projectDir = args[0]
		}

		// Get initial scope from flag
		initialScope, _ := cmd.Flags().GetString("initial-scope")

		// Initialize the project
		if err := git.Init(projectDir, initialScope); err != nil {
			fmt.Printf("Error initializing project: %v\n", err)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(initCmd)

	// Add flags
	initCmd.Flags().StringP("initial-scope", "s", "main", "defines the project initial scope name")
}
