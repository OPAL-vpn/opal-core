package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newCompletions() *cobra.Command {
	return &cobra.Command{
		Use:   "completions <bash|zsh|fish>",
		Short: "Print a shell completion script",
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(1)(cmd, args); err != nil {
				return err
			}

			switch args[0] {
			case "bash", "zsh", "fish":
				return nil
			default:
				return fmt.Errorf("unsupported shell %q (want bash, zsh or fish)", args[0])
			}
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			root, out := cmd.Root(), cmd.OutOrStdout()

			var err error
			switch args[0] {
			case "bash":
				err = root.GenBashCompletionV2(out, true)
			case "zsh":
				err = root.GenZshCompletion(out)
			case "fish":
				err = root.GenFishCompletion(out, true)
			}
			if err != nil {
				return failure{err}
			}

			return nil
		},
	}
}
