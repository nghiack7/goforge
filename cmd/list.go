package cmd

import (
	"fmt"

	"github.com/nghiack7/goforge/internal/scaffold"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List available project templates",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Available templates:")
		for _, t := range scaffold.AvailableTemplates {
			fmt.Printf("  %-12s %s\n", t.Name, t.Description)
		}
		fmt.Println("\nUsage: goforge new <name> --template <template>")
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
