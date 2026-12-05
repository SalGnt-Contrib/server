package plugin

import (
	"fmt"
	"runtime/debug"
)

const maxLoggedBuildDifferences = 5

// buildInfoDifferences compares the build information of a plugin with the
// server's and describes each difference in the Go version or in the version
// of a module both depend on. It must run before plugin.Open: a plugin built
// differently can stop the process inside plugin.Open with an unrecoverable
// runtime error. The check is best effort and misses some differences that make
// plugin.Open fail, such as different build flags.
func buildInfoDifferences(pluginInfo, serverInfo *debug.BuildInfo) []string {
	var differences []string
	if pluginInfo.GoVersion != serverInfo.GoVersion {
		differences = append(differences, fmt.Sprintf("go: plugin %s, server %s", pluginInfo.GoVersion, serverInfo.GoVersion))
	}

	serverDeps := make(map[string]*debug.Module, len(serverInfo.Deps))
	for _, dep := range serverInfo.Deps {
		serverDeps[dep.Path] = dep
	}
	for _, pluginDep := range pluginInfo.Deps {
		serverDep, ok := serverDeps[pluginDep.Path]
		if !ok {
			continue
		}
		if pluginVersion, serverVersion := moduleVersion(pluginDep), moduleVersion(serverDep); pluginVersion != serverVersion {
			differences = append(differences, fmt.Sprintf("%s: plugin %s, server %s", pluginDep.Path, pluginVersion, serverVersion))
		}
	}
	return differences
}

// moduleVersion returns the version of a module, followed by its replacement if
// it has one.
func moduleVersion(m *debug.Module) string {
	if m.Replace == nil {
		return m.Version
	}
	replacement := m.Replace.Path
	if m.Replace.Version != "" {
		replacement += " " + m.Replace.Version
	}
	return m.Version + " => " + replacement
}
