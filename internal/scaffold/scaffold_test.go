package scaffold

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerate_RestAPI(t *testing.T) {
	dir := t.TempDir()
	cfg := Config{
		Name:      "testapp",
		Module:    "github.com/test/testapp",
		Template:  "rest-api",
		OutputDir: filepath.Join(dir, "testapp"),
	}

	if err := Generate(Templates, cfg); err != nil {
		t.Fatalf("Generate rest-api: %v", err)
	}

	expectedFiles := []string{
		"main.go",
		"go.mod",
		"Dockerfile",
		"Makefile",
		".gitignore",
		"internal/config/config.go",
		"internal/handler/handler.go",
	}
	for _, f := range expectedFiles {
		path := filepath.Join(cfg.OutputDir, f)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("expected file %s not found", f)
		}
	}

	content, err := os.ReadFile(filepath.Join(cfg.OutputDir, "go.mod"))
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	if !strings.Contains(string(content), "github.com/test/testapp") {
		t.Error("go.mod does not contain module name")
	}
}

func TestGenerate_GRPC(t *testing.T) {
	dir := t.TempDir()
	cfg := Config{
		Name:      "testgrpc",
		Module:    "github.com/test/testgrpc",
		Template:  "grpc",
		OutputDir: filepath.Join(dir, "testgrpc"),
	}

	if err := Generate(Templates, cfg); err != nil {
		t.Fatalf("Generate grpc: %v", err)
	}

	expectedFiles := []string{"main.go", "go.mod", "Dockerfile", "Makefile", "proto/service.proto"}
	for _, f := range expectedFiles {
		path := filepath.Join(cfg.OutputDir, f)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("expected file %s not found", f)
		}
	}
}

func TestGenerate_Worker(t *testing.T) {
	dir := t.TempDir()
	cfg := Config{
		Name:      "testworker",
		Module:    "github.com/test/testworker",
		Template:  "worker",
		OutputDir: filepath.Join(dir, "testworker"),
	}

	if err := Generate(Templates, cfg); err != nil {
		t.Fatalf("Generate worker: %v", err)
	}

	expectedFiles := []string{"main.go", "go.mod", "Dockerfile", "Makefile"}
	for _, f := range expectedFiles {
		path := filepath.Join(cfg.OutputDir, f)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("expected file %s not found", f)
		}
	}
}

func TestGenerate_InvalidTemplate(t *testing.T) {
	dir := t.TempDir()
	cfg := Config{
		Name:      "bad",
		Module:    "github.com/test/bad",
		Template:  "nonexistent",
		OutputDir: filepath.Join(dir, "bad"),
	}

	err := Generate(Templates, cfg)
	if err == nil {
		t.Error("expected error for invalid template")
	}
}

func TestIsValidTemplate(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"rest-api", true},
		{"grpc", true},
		{"worker", true},
		{"invalid", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := IsValidTemplate(tt.name); got != tt.want {
			t.Errorf("IsValidTemplate(%q) = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestGenerate_OutputDirCreated(t *testing.T) {
	dir := t.TempDir()
	outputDir := filepath.Join(dir, "nested", "deep", "project")
	cfg := Config{
		Name:      "testapp",
		Module:    "github.com/test/testapp",
		Template:  "rest-api",
		OutputDir: outputDir,
	}

	if err := Generate(Templates, cfg); err != nil {
		t.Fatalf("Generate: %v", err)
	}

	if _, err := os.Stat(filepath.Join(outputDir, "main.go")); os.IsNotExist(err) {
		t.Error("main.go not created in nested output dir")
	}
}
