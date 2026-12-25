package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
	sdk "github.com/meibel-ai/meibel-go/v2"
)

var (
	agentsListOffset int64
	agentsListLimit int64
	agentsListSortBy string
	agentsListSortOrder string
	agentsListPublishedOnly bool
	agentsListDatasourceId string
	agentsListArtifactSchemaId string
	agentsListTag string
)

var agentsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List Agents",
	Long:  `List Agents`,
	Example: "meibel api agents list --offset=<value> --limit=<value>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		opts := &sdk.AgentsListOptions{}
		if cmd.Flags().Changed("offset") {
			opts.Offset = &agentsListOffset
		}
		if cmd.Flags().Changed("limit") {
			opts.Limit = &agentsListLimit
		}
		if cmd.Flags().Changed("sort-by") {
			opts.SortBy = &agentsListSortBy
		}
		if cmd.Flags().Changed("sort-order") {
			opts.SortOrder = &agentsListSortOrder
		}
		if cmd.Flags().Changed("published-only") {
			opts.PublishedOnly = &agentsListPublishedOnly
		}
		if cmd.Flags().Changed("datasource-id") {
			opts.DatasourceId = &agentsListDatasourceId
		}
		if cmd.Flags().Changed("artifact-schema-id") {
			opts.ArtifactSchemaId = &agentsListArtifactSchemaId
		}
		if cmd.Flags().Changed("tag") {
			opts.Tag = &agentsListTag
		}

		iter := client.Agents.List(ctx, opts)

		sp := tui.StartSpinner("List Agents")
		var items []interface{}
		for iter.Next(ctx) {
			items = append(items, iter.Item())
		}
		sp.Stop()
		if err := iter.Err(); err != nil {
			return err
		}

		return output.Print(items)
	},
}

func init() {
	agentsCmd.AddCommand(agentsListCmd)

	agentsListCmd.Flags().Int64VarP(&agentsListOffset, "offset", "", 0, "Number of items to skip")
	agentsListCmd.Flags().Int64VarP(&agentsListLimit, "limit", "", 20, "Maximum number of items to return")
	agentsListCmd.Flags().StringVarP(&agentsListSortBy, "sort-by", "", "created_at", "Field to sort by: created_at, name, display_name")
	agentsListCmd.Flags().StringVarP(&agentsListSortOrder, "sort-order", "", "desc", "Sort order: asc or desc")
	agentsListCmd.Flags().BoolVarP(&agentsListPublishedOnly, "published-only", "", false, "If true, return only published agents (latest published version per name)")
	agentsListCmd.Flags().StringVarP(&agentsListDatasourceId, "datasource-id", "", "", "Return only agents whose latest version uses this datasource ID")
	agentsListCmd.Flags().StringVarP(&agentsListArtifactSchemaId, "artifact-schema-id", "", "", "Return only agents whose latest version produces this artifact (catalog URN)")
	agentsListCmd.Flags().StringVarP(&agentsListTag, "tag", "", "", "Return only agents whose latest version carries this tag (e.g. 'batch-agent', 'batch-definition:<id>')")
}
