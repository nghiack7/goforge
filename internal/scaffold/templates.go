package scaffold

import "embed"

//go:embed all:templates
var Templates embed.FS

type TemplateInfo struct {
	Name        string
	Description string
}

var AvailableTemplates = []TemplateInfo{
	{Name: "rest-api", Description: "Production-ready REST API with health check, graceful shutdown, structured logging"},
	{Name: "grpc", Description: "gRPC service with health check, graceful shutdown, proto scaffold"},
	{Name: "worker", Description: "Background worker/consumer with graceful shutdown, health endpoint"},
}

func IsValidTemplate(name string) bool {
	for _, t := range AvailableTemplates {
		if t.Name == name {
			return true
		}
	}
	return false
}
