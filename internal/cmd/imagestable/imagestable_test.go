package imagestable

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExtractImageTags(t *testing.T) {
	t.Parallel()

	content := []byte(`
image:
  repository: rancher/example
  tag: "1.2.3"

sidecars:
  - name: keep
    repository: docker.io/library/busybox
    tag: latest
  - name: nested
    image:
      repository: rancher/nested
      tag: 4.5.6

templated:
  repository: rancher/templated
  tag: "{{ .Chart.AppVersion }}"
`)

	images, err := ExtractImageTags(content)
	if err != nil {
		t.Fatalf("ExtractImageTags() error = %v", err)
	}

	expected := map[string]string{
		"rancher/example":   "1.2.3",
		"rancher/nested":    "4.5.6",
		"rancher/templated": "{{ .Chart.AppVersion }}",
	}

	if len(images) != len(expected) {
		t.Fatalf("expected %d images, got %d: %#v", len(expected), len(images), images)
	}

	for image, tag := range expected {
		if got := images[image]; got != tag {
			t.Fatalf("expected %s to have tag %q, got %q", image, tag, got)
		}
	}
}

func TestGenerateMarkdownTableForRancherMonitoring(t *testing.T) {
	t.Parallel()

	repoPath := t.TempDir()

	writeFile(t, filepath.Join(repoPath, "packages", "rancher-monitoring", "100.0", "rancher-monitoring", "package.yaml"), "version: 100.0.1\n")
	writeFile(t, filepath.Join(repoPath, "packages", "rancher-monitoring", "101.0", "rancher-monitoring", "package.yaml"), "version: 101.0.0\n")

	writeFile(t, filepath.Join(repoPath, "charts", "rancher-monitoring", "100.0.1", "values.yaml"), `
prometheus:
  image:
    repository: rancher/prometheus
    tag: 1.0.0
`)
	writeFile(t, filepath.Join(repoPath, "charts", "rancher-monitoring", "101.0.0", "values.yaml"), `
prometheus:
  image:
    repository: rancher/prometheus
    tag: 1.1.0
grafana:
  image:
    repository: rancher/grafana
    tag: 2.0.0
`)

	table, err := GenerateMarkdownTable(repoPath, RancherMonitoring)
	if err != nil {
		t.Fatalf("GenerateMarkdownTable() error = %v", err)
	}

	expected := "" +
		"| Image | 100.0.1 | 101.0.0 |\n" +
		"| --- | --- | --- |\n" +
		"| `rancher/grafana` | — | 2.0.0 |\n" +
		"| `rancher/prometheus` | 1.0.0 | 1.1.0 |\n"

	if table != expected {
		t.Fatalf("unexpected table:\n%s\nexpected:\n%s", table, expected)
	}
}

func TestGenerateMarkdownTableForProjectMonitoring(t *testing.T) {
	t.Parallel()

	repoPath := t.TempDir()

	writeFile(t, filepath.Join(repoPath, "packages", "rancher-project-monitoring", "0.7", "package.yaml"), "version: 0.7.2\n")
	writeFile(t, filepath.Join(repoPath, "packages", "rancher-project-monitoring", "0.8", "package.yaml"), "version: 0.8.0\n")

	writeFile(t, filepath.Join(repoPath, "charts", "rancher-project-monitoring", "0.7.2", "values.yaml"), `
global:
  kubectl:
    repository: rancher/kubectl
    tag: v1
`)
	writeFile(t, filepath.Join(repoPath, "charts", "rancher-project-monitoring", "0.8.0", "charts", "grafana", "values.yaml"), `
image:
  repository: rancher/appco-grafana
  tag: 12.3.1
`)
	writeFile(t, filepath.Join(repoPath, "charts", "rancher-project-monitoring", "0.8.0", "values.yaml"), `
global:
  kubectl:
    repository: rancher/kubectl
    tag: v2
`)

	table, err := GenerateMarkdownTable(repoPath, RancherProjectMonitoring)
	if err != nil {
		t.Fatalf("GenerateMarkdownTable() error = %v", err)
	}

	expected := "" +
		"| Image | 0.7.2 | 0.8.0 |\n" +
		"| --- | --- | --- |\n" +
		"| `rancher/appco-grafana` | — | 12.3.1 |\n" +
		"| `rancher/kubectl` | v1 | v2 |\n"

	if table != expected {
		t.Fatalf("unexpected table:\n%s\nexpected:\n%s", table, expected)
	}
}

func TestGenerateMarkdownTableForRancherLogging(t *testing.T) {
	t.Parallel()

	repoPath := t.TempDir()

	writeFile(t, filepath.Join(repoPath, "packages", "rancher-logging", "4.10", "package.yaml"), "version: 4.10.0-rancher.23\n")
	writeFile(t, filepath.Join(repoPath, "charts", "rancher-logging", "4.10.0-rancher.23", "values.yaml"), `
image:
  repository: rancher/mirrored-kube-logging-logging-operator
  tag: 4.10.0
`)

	table, err := GenerateMarkdownTable(repoPath, RancherLogging)
	if err != nil {
		t.Fatalf("GenerateMarkdownTable() error = %v", err)
	}

	expected := "" +
		"| Image | 4.10.0-rancher.23 |\n" +
		"| --- | --- |\n" +
		"| `rancher/mirrored-kube-logging-logging-operator` | 4.10.0 |\n"

	if table != expected {
		t.Fatalf("unexpected table:\n%s\nexpected:\n%s", table, expected)
	}
}

func TestGenerateCombinedMarkdownTableForRancherLoggingStack(t *testing.T) {
	t.Parallel()

	repoPath := t.TempDir()

	writeFile(t, filepath.Join(repoPath, "packages", "rancher-logging", "4.10", "package.yaml"), "version: 4.10.0-rancher.23\n")
	writeFile(t, filepath.Join(repoPath, "charts", "rancher-logging", "4.10.0-rancher.23", "values.yaml"), `
image:
  repository: rancher/mirrored-kube-logging-logging-operator
  tag: 4.10.0
`)
	writeFile(t, filepath.Join(repoPath, "charts", "rancher-logging-crd", "4.10.0-rancher.23", "Chart.yaml"), "apiVersion: v2\nname: rancher-logging-crd\n")

	table, err := GenerateCombinedMarkdownTable(repoPath, RancherLogging, RancherLoggingCRD)
	if err != nil {
		t.Fatalf("GenerateCombinedMarkdownTable() error = %v", err)
	}

	expected := "" +
		"| Image | 4.10.0-rancher.23 |\n" +
		"| --- | --- |\n" +
		"| `rancher/mirrored-kube-logging-logging-operator` | 4.10.0 |\n"

	if table != expected {
		t.Fatalf("unexpected table:\n%s\nexpected:\n%s", table, expected)
	}
}

func writeFile(t *testing.T, path string, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll(%q) error = %v", path, err)
	}

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(%q) error = %v", path, err)
	}
}
