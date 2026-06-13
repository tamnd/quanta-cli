package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) latestCmd() *cobra.Command {
	var (
		limit int
		page  int
	)
	cmd := &cobra.Command{
		Use:   "latest",
		Short: "List the latest Quanta Magazine articles",
		RunE: func(cmd *cobra.Command, _ []string) error {
			a.progressf("fetching latest articles...")
			articles, err := a.client.Latest(cmd.Context(), limit, page)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(articles, len(articles))
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 10, "number of articles to return")
	cmd.Flags().IntVar(&page, "page", 1, "page number (1-based)")
	return cmd
}
