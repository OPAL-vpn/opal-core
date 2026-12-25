package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/OPAL-vpn/opal-core/internal/app"
)

func newVersion(name string, a app.Application) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version of the program",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			info, err := a.Queries.Version.Handle(cmd.Context())
			if err != nil {
				return failure{err}
			}

			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s %s (commit %s, %s)\n",
				name, info.Version, info.Commit, info.GoVersion)
			if err != nil {
				return failure{err}
			}

			return nil
		},
	}
}
