package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"os"
)

var rootCmd = &cobra.Command{
	Use:   "troublesnap",
	Short: "Troublesnap - Compare troubleshoot.sh bundles using AI",
	Long:  `A CLI tool to analyze and compare Kubernetes troubleshoot bundles using embeddings and LLMs.`,
}

func Execute() {
	rootCmd.AddCommand(snapshotCmd)
	rootCmd.AddCommand(compareCmd)
	rootCmd.AddCommand(fixSuggestCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
