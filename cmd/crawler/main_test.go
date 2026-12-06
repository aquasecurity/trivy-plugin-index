package main

import (
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"gopkg.in/yaml.v3"
)

func TestPluginMaintainer(t *testing.T) {
	for _, maintainer := range []string{"aquasecurity", "AkihiroSuda", "devashridatta-dotcom"} {
		t.Run(maintainer, func(t *testing.T) {
			var plugin Plugin
			manifest := "name: srac\nversion: 0.1.0\nrepository: github.com/devashridatta-dotcom/trivy-plugin-srac\nmaintainer: " + maintainer + "\nsummary: Correlate Trivy results with SRAC assertions\n"
			if err := yaml.NewDecoder(strings.NewReader(manifest)).Decode(&plugin); err != nil {
				t.Fatal(err)
			}
			if err := validate.Struct(plugin); err != nil {
				t.Fatalf("valid maintainer rejected: %v", err)
			}
		})
	}
}

func TestPluginRequiredFields(t *testing.T) {
	for _, field := range []string{"Name", "Version", "Repository", "Maintainer", "Summary"} {
		t.Run(field, func(t *testing.T) {
			plugin := Plugin{
				Name:       "srac",
				Version:    "0.1.0",
				Repository: "github.com/devashridatta-dotcom/trivy-plugin-srac",
				Maintainer: "devashridatta-dotcom",
				Summary:    "Correlate Trivy results with SRAC assertions",
			}
			switch field {
			case "Name":
				plugin.Name = ""
			case "Version":
				plugin.Version = ""
			case "Repository":
				plugin.Repository = ""
			case "Maintainer":
				plugin.Maintainer = ""
			case "Summary":
				plugin.Summary = ""
			}
			err := validate.Struct(plugin)
			errs, ok := err.(validator.ValidationErrors)
			if !ok || len(errs) != 1 || errs[0].StructField() != field || errs[0].Tag() != "required" {
				t.Fatalf("expected only %s required error, got %v", field, err)
			}
		})
	}
}
