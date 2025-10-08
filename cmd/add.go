/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/patchware-org/shush/internal/git"
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new secret to the current environment",
	Long: `Encrypt and add a new secret to the current environment and scope.

You can add secrets like API keys, DB URLs, and tokens. Secrets are encrypted
locally and can be synced securely with your team using 'push'.`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			fmt.Printf("error: no files specified\n")
			return
		}

		err := git.Add(args...)
		if err != nil {
			fmt.Printf("error adding file arguments: %v\n", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
