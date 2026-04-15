package monitoring

import (
	"errors"
	"fmt"
	"os"

	helpers "github.com/rancher/ob-charts-tool/internal/cmd"
	"github.com/rancher/ob-charts-tool/internal/cmd/imagestable"

	"github.com/rancher/ob-charts-tool/cmd/groups"
	"github.com/spf13/cobra"
)

var imagesTableCmd = &cobra.Command{
	Use:     "imagesTable",
	Short:   "Generate a markdown table of Rancher Monitoring image tags by supported version",
	GroupID: groups.MonitoringGroup.ID,
	Args:    repoPathArgs,
	RunE: func(_ *cobra.Command, args []string) error {
		return runImagesTable(args, imagestable.RancherMonitoring)
	},
}

var projectImagesTableCmd = &cobra.Command{
	Use:     "projectImagesTable",
	Short:   "Generate a markdown table of Rancher Project Monitoring image tags by supported version",
	GroupID: groups.MonitoringGroup.ID,
	Args:    repoPathArgs,
	RunE: func(_ *cobra.Command, args []string) error {
		return runImagesTable(args, imagestable.RancherProjectMonitoring)
	},
}

func repoPathArgs(_ *cobra.Command, args []string) error {
	if len(args) == 0 || len(args) == 1 {
		if helpers.IsDataFromStdin() {
			return errors.New("does not accept input from stdin")
		}
		return nil
	}

	return errors.New("you must provide either 0 or 1 arguments")
}

func runImagesTable(args []string, layout imagestable.ChartLayout) error {
	repoPath, err := repoPathFromArgs(args)
	if err != nil {
		return err
	}

	table, err := imagestable.GenerateMarkdownTable(repoPath, layout)
	if err != nil {
		return err
	}

	fmt.Print(table)
	return nil
}

func repoPathFromArgs(args []string) (string, error) {
	if len(args) == 1 {
		return args[0], nil
	}

	return os.Getwd()
}
