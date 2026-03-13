/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "moon",
	Short: "List the next 4 phases in the moon's cycle.",
	Long: "List the next 4 phases in the moon's cycle.  All times used are UTC and do not adjust to the user's timezone.",
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
