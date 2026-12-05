package plugin

import (
	"runtime/debug"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestBuildInfoDifferences checks which differences between a plugin's build
// and the server's are reported.
func TestBuildInfoDifferences(t *testing.T) {
	server := &debug.BuildInfo{
		GoVersion: "go1.27.4",
		Deps: []*debug.Module{
			{Path: "github.com/gin-gonic/gin", Version: "v1.11.0"},
			{Path: "github.com/gotify/plugin-api", Version: "v1.0.0"},
			{Path: "gopkg.in/yaml.v3", Version: "v3.0.1", Replace: &debug.Module{Path: "example.com/yaml", Version: "v3.0.2"}},
			{Path: "only/in/server", Version: "v1.0.0"},
		},
	}

	tests := []struct {
		name     string
		plugin   *debug.BuildInfo
		expected []string
	}{
		{
			name: "matching builds",
			plugin: &debug.BuildInfo{
				GoVersion: "go1.27.4",
				Deps: []*debug.Module{
					{Path: "github.com/gin-gonic/gin", Version: "v1.11.0"},
					{Path: "gopkg.in/yaml.v3", Version: "v3.0.1", Replace: &debug.Module{Path: "example.com/yaml", Version: "v3.0.2"}},
				},
			},
		},
		{
			name: "modules only one side has",
			plugin: &debug.BuildInfo{
				GoVersion: "go1.27.4",
				Deps: []*debug.Module{
					{Path: "github.com/gin-gonic/gin", Version: "v1.11.0"},
					{Path: "only/in/plugin", Version: "v2.0.0"},
				},
			},
		},
		{
			name:     "different Go version",
			plugin:   &debug.BuildInfo{GoVersion: "go1.26.0"},
			expected: []string{"go: plugin go1.26.0, server go1.27.4"},
		},
		{
			name: "different version of a shared module",
			plugin: &debug.BuildInfo{
				GoVersion: "go1.27.4",
				Deps: []*debug.Module{
					{Path: "github.com/gin-gonic/gin", Version: "v1.10.0"},
					{Path: "github.com/gotify/plugin-api", Version: "v1.0.0"},
				},
			},
			expected: []string{"github.com/gin-gonic/gin: plugin v1.10.0, server v1.11.0"},
		},
		{
			name: "different replacement",
			plugin: &debug.BuildInfo{
				GoVersion: "go1.27.4",
				Deps: []*debug.Module{
					{Path: "gopkg.in/yaml.v3", Version: "v3.0.1", Replace: &debug.Module{Path: "../yaml"}},
				},
			},
			expected: []string{"gopkg.in/yaml.v3: plugin v3.0.1 => ../yaml, server v3.0.1 => example.com/yaml v3.0.2"},
		},
		{
			name: "replacement only on one side",
			plugin: &debug.BuildInfo{
				GoVersion: "go1.27.4",
				Deps: []*debug.Module{
					{Path: "gopkg.in/yaml.v3", Version: "v3.0.1"},
				},
			},
			expected: []string{"gopkg.in/yaml.v3: plugin v3.0.1, server v3.0.1 => example.com/yaml v3.0.2"},
		},
		{
			name: "several differences",
			plugin: &debug.BuildInfo{
				GoVersion: "go1.26.0",
				Deps: []*debug.Module{
					{Path: "github.com/gin-gonic/gin", Version: "v1.10.0"},
					{Path: "github.com/gotify/plugin-api", Version: "v0.9.0"},
				},
			},
			expected: []string{
				"go: plugin go1.26.0, server go1.27.4",
				"github.com/gin-gonic/gin: plugin v1.10.0, server v1.11.0",
				"github.com/gotify/plugin-api: plugin v0.9.0, server v1.0.0",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, buildInfoDifferences(tt.plugin, server))
		})
	}
}
