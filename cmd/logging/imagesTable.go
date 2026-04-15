package logging

import (
	"errors"
	"fmt"
	"os"

	"github.com/rancher/ob-charts-tool/cmd/groups"
	helpers "github.com/rancher/ob-charts-tool/internal/cmd"
	"github.com/rancher/ob-charts-tool/internal/cmd/imagestable"
	"github.com/spf13/cobra"
)

var imagesTableCmd = &cobra.Command{
	Use:     "imagesTable",
	Short:   "Generate a markdown table of Rancher Logging stack image tags by supported version",
	GroupID: groups.LoggingGroup.ID,
	Args:    repoPathArgs,
	RunE: func(_ *cobra.Command, args []string) error {
		return runImagesTable(args, imagestable.RancherLogging, imagestable.RancherLoggingCRD)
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

func runImagesTable(args []string, layouts ...imagestable.ChartLayout) error {
	repoPath, err := repoPathFromArgs(args)
	if err != nil {
		return err
	}

	table, err := imagestable.GenerateCombinedMarkdownTable(repoPath, layouts...)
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
