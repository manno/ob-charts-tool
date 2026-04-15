package imagestable

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

type ChartLayout struct {
	Name              string
	PackageDir        string
	PackageFileSuffix string
	ChartDir          string
}

var RancherMonitoring = ChartLayout{
	Name:              "rancher-monitoring",
	PackageDir:        filepath.Join("packages", "rancher-monitoring"),
	PackageFileSuffix: filepath.Join("rancher-monitoring", "package.yaml"),
	ChartDir:          filepath.Join("charts", "rancher-monitoring"),
}

var RancherProjectMonitoring = ChartLayout{
	Name:              "rancher-project-monitoring",
	PackageDir:        filepath.Join("packages", "rancher-project-monitoring"),
	PackageFileSuffix: "package.yaml",
	ChartDir:          filepath.Join("charts", "rancher-project-monitoring"),
}

var RancherLogging = ChartLayout{
	Name:              "rancher-logging",
	PackageDir:        filepath.Join("packages", "rancher-logging"),
	PackageFileSuffix: "package.yaml",
	ChartDir:          filepath.Join("charts", "rancher-logging"),
}

var RancherLoggingCRD = ChartLayout{
	Name:              "rancher-logging-crd",
	PackageDir:        filepath.Join("packages", "rancher-logging"),
	PackageFileSuffix: "package.yaml",
	ChartDir:          filepath.Join("charts", "rancher-logging-crd"),
}

type packageFile struct {
	Version string `yaml:"version"`
}

func GenerateMarkdownTable(repoPath string, layout ChartLayout) (string, error) {
	return GenerateCombinedMarkdownTable(repoPath, layout)
}

func GenerateCombinedMarkdownTable(repoPath string, layouts ...ChartLayout) (string, error) {
	if len(layouts) == 0 {
		return "", fmt.Errorf("at least one chart layout must be provided")
	}

	versions := make([]string, 0)
	seenVersions := make(map[string]struct{})
	imageTagsByVersion := make(map[string]map[string]string)

	for _, layout := range layouts {
		layoutVersions, err := collectLayoutVersionsAndImages(repoPath, layout, imageTagsByVersion)
		if err != nil {
			return "", err
		}

		for _, version := range layoutVersions {
			if _, ok := seenVersions[version]; ok {
				continue
			}
			seenVersions[version] = struct{}{}
			versions = append(versions, version)
		}
	}

	return renderMarkdownTable(versions, imageTagsByVersion), nil
}

func collectLayoutVersionsAndImages(repoPath string, layout ChartLayout, imageTagsByVersion map[string]map[string]string) ([]string, error) {
	packageFiles, err := findPackageFiles(repoPath, layout)
	if err != nil {
		return nil, err
	}

	versions := make([]string, 0, len(packageFiles))

	for _, pkgPath := range packageFiles {
		version, err := readPackageVersion(pkgPath)
		if err != nil {
			return nil, err
		}

		versions = append(versions, version)

		chartVersionDir := filepath.Join(repoPath, layout.ChartDir, version)
		valuesFiles, err := findValuesFiles(chartVersionDir)
		if err != nil {
			return nil, err
		}

		for _, valuesFile := range valuesFiles {
			images, err := extractImageTagsFromValuesFile(valuesFile)
			if err != nil {
				return nil, err
			}

			for image, tag := range images {
				if _, ok := imageTagsByVersion[image]; !ok {
					imageTagsByVersion[image] = make(map[string]string)
				}
				imageTagsByVersion[image][version] = tag
			}
		}
	}

	return versions, nil
}

func findPackageFiles(repoPath string, layout ChartLayout) ([]string, error) {
	packageRoot := filepath.Join(repoPath, layout.PackageDir)
	if _, err := os.Stat(packageRoot); err != nil {
		return nil, fmt.Errorf("unable to access package directory %q: %w", packageRoot, err)
	}

	matches := make([]string, 0)
	err := filepath.WalkDir(packageRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || filepath.Base(path) != "package.yaml" {
			return nil
		}

		relPath, err := filepath.Rel(packageRoot, path)
		if err != nil {
			return err
		}
		if filepath.ToSlash(relPath) == layout.PackageFileSuffix || strings.HasSuffix(filepath.ToSlash(relPath), filepath.ToSlash(layout.PackageFileSuffix)) {
			matches = append(matches, path)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("unable to scan package directory %q: %w", packageRoot, err)
	}

	sort.Strings(matches)
	if len(matches) == 0 {
		return nil, fmt.Errorf("no package.yaml files found for %s under %q", layout.Name, packageRoot)
	}

	return matches, nil
}

func readPackageVersion(pkgPath string) (string, error) {
	content, err := os.ReadFile(pkgPath)
	if err != nil {
		return "", fmt.Errorf("unable to read package file %q: %w", pkgPath, err)
	}

	var pkg packageFile
	if err := yaml.Unmarshal(content, &pkg); err != nil {
		return "", fmt.Errorf("unable to parse package file %q: %w", pkgPath, err)
	}
	if pkg.Version == "" {
		return "", fmt.Errorf("package file %q does not define a version", pkgPath)
	}

	return pkg.Version, nil
}

func findValuesFiles(chartVersionDir string) ([]string, error) {
	if _, err := os.Stat(chartVersionDir); err != nil {
		return nil, fmt.Errorf("unable to access chart directory %q: %w", chartVersionDir, err)
	}

	matches := make([]string, 0)
	err := filepath.WalkDir(chartVersionDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !d.IsDir() && filepath.Base(path) == "values.yaml" {
			matches = append(matches, path)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("unable to scan values files under %q: %w", chartVersionDir, err)
	}

	sort.Strings(matches)
	return matches, nil
}

func extractImageTagsFromValuesFile(path string) (map[string]string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("unable to read values file %q: %w", path, err)
	}

	images, err := ExtractImageTags(content)
	if err != nil {
		return nil, fmt.Errorf("unable to parse values file %q: %w", path, err)
	}

	return images, nil
}

func ExtractImageTags(content []byte) (map[string]string, error) {
	decoder := yaml.NewDecoder(strings.NewReader(string(content)))
	images := make(map[string]string)

	for {
		var node yaml.Node
		err := decoder.Decode(&node)
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			return nil, err
		}

		collectImages(&node, images)
	}

	return images, nil
}

func collectImages(node *yaml.Node, images map[string]string) {
	if node == nil {
		return
	}

	switch node.Kind {
	case yaml.DocumentNode:
		for _, child := range node.Content {
			collectImages(child, images)
		}
	case yaml.MappingNode:
		var repository string
		var tag string

		for idx := 0; idx+1 < len(node.Content); idx += 2 {
			key := node.Content[idx]
			value := node.Content[idx+1]

			switch key.Value {
			case "repository":
				repository = strings.Trim(value.Value, "\"")
			case "tag":
				tag = strings.Trim(value.Value, "\"")
			}

			collectImages(value, images)
		}

		if strings.HasPrefix(repository, "rancher/") && tag != "" {
			images[repository] = tag
		}
	case yaml.SequenceNode:
		for _, child := range node.Content {
			collectImages(child, images)
		}
	case yaml.AliasNode:
		collectImages(node.Alias, images)
	}
}

func renderMarkdownTable(versions []string, imageTagsByVersion map[string]map[string]string) string {
	images := make([]string, 0, len(imageTagsByVersion))
	for image := range imageTagsByVersion {
		images = append(images, image)
	}
	sort.Strings(images)

	var builder strings.Builder
	builder.WriteString("| Image |")
	for _, version := range versions {
		builder.WriteString(" ")
		builder.WriteString(version)
		builder.WriteString(" |")
	}
	builder.WriteString("\n")

	builder.WriteString("| --- |")
	for range versions {
		builder.WriteString(" --- |")
	}
	builder.WriteString("\n")

	for _, image := range images {
		builder.WriteString("| `")
		builder.WriteString(image)
		builder.WriteString("` |")
		for _, version := range versions {
			tag := "—"
			if versionTags, ok := imageTagsByVersion[image]; ok {
				if versionTag, ok := versionTags[version]; ok && versionTag != "" {
					tag = versionTag
				}
			}
			builder.WriteString(" ")
			builder.WriteString(tag)
			builder.WriteString(" |")
		}
		builder.WriteString("\n")
	}

	return builder.String()
}
