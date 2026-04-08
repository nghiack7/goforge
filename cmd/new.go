package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/nghiack7/goforge/internal/scaffold"
	"github.com/spf13/cobra"
)

var projectNameRegex = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

func isValidProjectName(name string) bool {
	return projectNameRegex.MatchString(name)
}

var templateFlag string

var newCmd = &cobra.Command{
	Use:   "new <project-name>",
	Short: "Create a new Go project from a template",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		if !isValidProjectName(name) {
			return fmt.Errorf("invalid project name %q: must start with a letter, contain only lowercase letters, numbers, and hyphens", name)
		}

		if !scaffold.IsValidTemplate(templateFlag) {
			return fmt.Errorf("unknown template %q. Run 'goforge list' to see available templates", templateFlag)
		}

		outputDir := filepath.Join(".", name)
		if _, err := os.Stat(outputDir); err == nil {
			return fmt.Errorf("directory %q already exists", outputDir)
		}

		cfg := scaffold.Config{
			Name:     name,
			Module:   fmt.Sprintf("github.com/%s/%s", name, name),
			Template: templateFlag,
			OutputDir: outputDir,
		}

		fmt.Printf("Creating %s project %q...\n", templateFlag, name)
		if err := scaffold.Generate(scaffold.Templates, cfg); err != nil {
			return fmt.Errorf("generate project: %w", err)
		}

		fmt.Printf("\nProject %q created successfully!\n\n", name)
		fmt.Println("Next steps:")
		fmt.Printf("  cd %s\n", name)
		fmt.Println("  go mod tidy")
		fmt.Println("  make run")
		return nil
	},
}

func init() {
	newCmd.Flags().StringVarP(&templateFlag, "template", "t", "rest-api", "Template to use (rest-api, grpc, worker)")
	rootCmd.AddCommand(newCmd)
}
