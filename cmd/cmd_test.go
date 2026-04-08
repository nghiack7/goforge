package cmd

import (
	"testing"

	"github.com/nghiack7/goforge/internal/scaffold"
)

func TestTemplateFlag_Default(t *testing.T) {
	defVal := newCmd.Flags().Lookup("template").DefValue
	if defVal != "rest-api" {
		t.Errorf("expected default template rest-api, got %q", defVal)
	}
}

func TestTemplateFlag_Invalid(t *testing.T) {
	if scaffold.IsValidTemplate("nonexistent") {
		t.Error("expected nonexistent template to be invalid")
	}
}

func TestTemplateFlag_AllValid(t *testing.T) {
	for _, name := range []string{"rest-api", "grpc", "worker"} {
		if !scaffold.IsValidTemplate(name) {
			t.Errorf("expected %q to be valid template", name)
		}
	}
}

func TestVersionCommand(t *testing.T) {
	if Version == "" {
		t.Error("version should not be empty")
	}
}

func TestIsValidProjectName(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"myapp", true},
		{"my-app", true},
		{"app123", true},
		{"a", true},
		{"../evil", false},
		{"MyApp", false},
		{"-bad", false},
		{"", false},
		{"has space", false},
		{"has/slash", false},
	}
	for _, tt := range tests {
		if got := isValidProjectName(tt.name); got != tt.want {
			t.Errorf("isValidProjectName(%q) = %v, want %v", tt.name, got, tt.want)
		}
	}
}
