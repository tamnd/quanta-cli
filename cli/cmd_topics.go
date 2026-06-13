package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) topicsCmd() *cobra.Command {
	var limit int
	cmd := &cobra.Command{
		Use:   "topics",
		Short: "List Quanta Magazine topics/tags by article count",
		RunE: func(cmd *cobra.Command, _ []string) error {
			a.progressf("fetching topics...")
			tags, err := a.client.Topics(cmd.Context(), limit)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(tags, len(tags))
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 20, "number of topics to return")
	return cmd
}
