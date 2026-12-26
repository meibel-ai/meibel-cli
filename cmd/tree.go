package cmd

// Generated from forge.yaml targets.go-cli.tree. Hand-written commands attach to the
// *GroupCmd variables below in their init functions.

import (
	"github.com/spf13/cobra"

	"github.com/meibel-ai/meibel-cli/internal/tree"
)

// apiCmd holds every generated operation, named as generated.
var apiCmd = &cobra.Command{
	Use:   "api",
	Short: "Every API operation, named as in the API reference",
	RunE:  tree.UnknownSubcommand,
	GroupID: "more",
}

var (
	datasourcesGroupCmd = &cobra.Command{
		Use:   "datasources",
		Short: "Data sources: the files Meibel reads, indexes and answers from",
		RunE:  tree.UnknownSubcommand,
		GroupID: "data",
	}
	documentsGroupCmd = &cobra.Command{
		Use:   "documents",
		Short: "Parse and transform single documents",
		RunE:  tree.UnknownSubcommand,
		GroupID: "data",
	}
	integrationsGroupCmd = &cobra.Command{
		Use:   "integrations",
		Short: "The systems a data source can read from",
		RunE:  tree.UnknownSubcommand,
		GroupID: "data",
	}
	agentsGroupCmd = &cobra.Command{
		Use:   "agents",
		Short: "Agents: create, deploy and run them",
		RunE:  tree.UnknownSubcommand,
		GroupID: "agents",
	}
	sessionsGroupCmd = &cobra.Command{
		Use:   "sessions",
		Short: "Read a conversation's messages and answers",
		RunE:  tree.UnknownSubcommand,
		GroupID: "agents",
	}
	batchesGroupCmd = &cobra.Command{
		Use:   "batches",
		Short: "Run an agent over many inputs",
		RunE:  tree.UnknownSubcommand,
		GroupID: "agents",
	}
	schemasGroupCmd = &cobra.Command{
		Use:   "schemas",
		Short: "Shapes for an agent's structured answers",
		RunE:  tree.UnknownSubcommand,
		GroupID: "agents",
	}
	policiesGroupCmd = &cobra.Command{
		Use:   "policies",
		Short: "What an agent may do, and what needs approval",
		RunE:  tree.UnknownSubcommand,
		GroupID: "agents",
	}
	agentsSessionsGroupCmd = &cobra.Command{
		Use:   "sessions",
		Short: "An agent's conversations",
		RunE:  tree.UnknownSubcommand,
	}
	agentsVersionsGroupCmd = &cobra.Command{
		Use:   "versions",
		Short: "An agent's saved versions",
		RunE:  tree.UnknownSubcommand,
	}
	agentsDeploymentsGroupCmd = &cobra.Command{
		Use:   "deployments",
		Short: "Named versions of an agent that applications run",
		RunE:  tree.UnknownSubcommand,
	}
)

var (
	lookupDatasourceId = &tree.Lookup{
		Noun:      "data source",
		Path:      "/datasources",
		Query:     map[string]string{"page_size": "1000"},
		ID:        "id",
		NameFields: []string{"name"},
		IDPattern: "^ds_",
		List:      "meibel datasources list",
	}
	lookupAgentId = &tree.Lookup{
		Noun:      "agent",
		Path:      "/agents",
		Query:     map[string]string{"limit": "500"},
		ID:        "agent_id",
		NameFields: []string{"name", "display_name"},
		List:      "meibel agents list",
	}
	lookupArtifactId = &tree.Lookup{
		Noun:      "schema",
		Path:      "/artifact-schemas",
		Query:     map[string]string{"limit": "500"},
		ID:        "id",
		NameFields: []string{"name", "display_name"},
		List:      "meibel schemas list",
	}
	lookupPolicyId = &tree.Lookup{
		Noun:      "policy",
		Path:      "/execution-policies",
		ID:        "id",
		NameFields: []string{"name"},
		List:      "meibel policies list",
	}
	lookupDefinitionId = &tree.Lookup{
		Noun:      "batch",
		Path:      "/batch-definitions",
		Query:     map[string]string{"limit": "500"},
		ID:        "id",
		NameFields: []string{"name"},
		List:      "meibel batches list",
	}
)

// buildTree adds the commands people type, and the previous names, once every generated
// command has its flags.
func buildTree() {
	rootCmd.Long = `Load files into Meibel, run agents, and manage your project from the terminal.
Names work wherever an id does: meibel datasources show Contracts.`
	rootCmd.AddGroup(&cobra.Group{ID: "data", Title: "Data"})
	rootCmd.AddGroup(&cobra.Group{ID: "agents", Title: "Agents"})
	rootCmd.AddGroup(&cobra.Group{ID: "setup", Title: "Setup"})
	rootCmd.AddGroup(&cobra.Group{ID: "more", Title: "More"})
	versionCmd.GroupID = "setup"
	configCmd.GroupID = "setup"
	completionCmd.GroupID = "setup"
	rootCmd.SetHelpCommandGroupID("setup")
	rootCmd.AddCommand(apiCmd)
	rootCmd.AddCommand(datasourcesGroupCmd)
	rootCmd.AddCommand(documentsGroupCmd)
	rootCmd.AddCommand(integrationsGroupCmd)
	rootCmd.AddCommand(agentsGroupCmd)
	rootCmd.AddCommand(sessionsGroupCmd)
	rootCmd.AddCommand(batchesGroupCmd)
	rootCmd.AddCommand(schemasGroupCmd)
	rootCmd.AddCommand(policiesGroupCmd)
	agentsGroupCmd.AddCommand(agentsSessionsGroupCmd)
	agentsGroupCmd.AddCommand(agentsVersionsGroupCmd)
	agentsGroupCmd.AddCommand(agentsDeploymentsGroupCmd)

	datasourcesGroupCmd.AddCommand(tree.Wrap(datasourcesListCmd, tree.Spec{
		Use:     "list",
		Short:   "List data sources",
	}))
	datasourcesGroupCmd.AddCommand(tree.Wrap(datasourcesGetCmd, tree.Spec{
		Use:     "show DATASOURCE",
		Short:   "Show a data source",
		Example: `meibel datasources show Contracts
meibel datasources show ds_8f2kQ1`,
		Args:    []tree.Arg{{Target: 0, Lookup: lookupDatasourceId}},
	}))
	datasourcesGroupCmd.AddCommand(tree.Wrap(datasourcesCreateCmd, tree.Spec{
		Use:     "create",
		Short:   "Create a data source",
	}))
	datasourcesGroupCmd.AddCommand(tree.Wrap(datasourcesUpdateCmd, tree.Spec{
		Use:     "update DATASOURCE",
		Short:   "Change a data source's name, description or settings",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupDatasourceId}},
	}))
	datasourcesGroupCmd.AddCommand(tree.Wrap(datasourcesDeleteCmd, tree.Spec{
		Use:     "delete DATASOURCE",
		Short:   "Delete a data source and its files",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupDatasourceId}},
	}))
	datasourcesGroupCmd.AddCommand(tree.Wrap(dataElementsListCmd, tree.Spec{
		Use:     "files DATASOURCE",
		Short:   "List a data source's files and how far each has been read",
		Example: `meibel datasources files Contracts
meibel datasources files Contracts --stage-status failed`,
		Args:    []tree.Arg{{Target: 0, Lookup: lookupDatasourceId}},
		Columns: []string{"id", "name", "size", "media_type", "updated_at"},
	}))
	datasourcesGroupCmd.AddCommand(tree.Wrap(dataElementsSearchCmd, tree.Spec{
		Use:     "search DATASOURCE",
		Short:   "Search a data source's files",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupDatasourceId}},
	}))
	datasourcesGroupCmd.AddCommand(tree.Wrap(ingestGetStatusCmd, tree.Spec{
		Use:     "status DATASOURCE",
		Short:   "Show how reading and indexing are going",
		Example: `meibel datasources status Contracts`,
		Args:    []tree.Arg{{Target: 0, Lookup: lookupDatasourceId}},
	}))
	datasourcesGroupCmd.AddCommand(tree.Wrap(ingestTriggerCmd, tree.Spec{
		Use:     "index DATASOURCE",
		Short:   "Read and index files again",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupDatasourceId}},
	}))
	datasourcesGroupCmd.AddCommand(tree.Wrap(ingestListRunsCmd, tree.Spec{
		Use:     "runs DATASOURCE",
		Short:   "List past indexing runs",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupDatasourceId}},
	}))
	datasourcesGroupCmd.AddCommand(tree.Wrap(fileUploadsListUploadsCmd, tree.Spec{
		Use:     "uploads DATASOURCE",
		Short:   "List uploads and each file's result",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupDatasourceId}},
	}))
	documentsGroupCmd.AddCommand(tree.Wrap(documentsParseCmd, tree.Spec{
		Use:     "parse",
		Short:   "Parse a document into text, tables and layout",
	}))
	documentsGroupCmd.AddCommand(tree.Wrap(documentsTransformCmd, tree.Spec{
		Use:     "transform",
		Short:   "Extract structured data from a document, and wait for it",
	}))
	documentsGroupCmd.AddCommand(tree.Wrap(documentsGetStatusCmd, tree.Spec{
		Use:     "status JOB-ID",
		Short:   "Show a parse or transform job's status",
		Args:    []tree.Arg{{Target: 0}},
	}))
	documentsGroupCmd.AddCommand(tree.Wrap(documentsGetResultCmd, tree.Spec{
		Use:     "result JOB-ID",
		Short:   "Show a parse or transform job's result",
		Args:    []tree.Arg{{Target: 0}},
	}))
	integrationsGroupCmd.AddCommand(tree.Wrap(integrationsListCmd, tree.Spec{
		Use:     "list",
		Short:   "List integrations",
		Columns: []string{"id", "name", "connector_name", "sync_status"},
	}))
	integrationsGroupCmd.AddCommand(tree.Wrap(integrationsGetCmd, tree.Spec{
		Use:     "show INTEGRATION-ID",
		Short:   "Show an integration and its settings",
		Args:    []tree.Arg{{Target: 0}},
	}))
	agentsGroupCmd.AddCommand(tree.Wrap(agentsListCmd, tree.Spec{
		Use:     "list",
		Short:   "List agents",
		Columns: []string{"agent_id", "display_name", "last_execution_status", "last_execution_time"},
	}))
	agentsGroupCmd.AddCommand(tree.Wrap(agentsGetCmd, tree.Spec{
		Use:     "show AGENT",
		Short:   "Show an agent's current version",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupAgentId}},
	}))
	agentsGroupCmd.AddCommand(tree.Wrap(agentsCreateCmd, tree.Spec{
		Use:     "create",
		Short:   "Create an agent",
	}))
	agentsGroupCmd.AddCommand(tree.Wrap(agentsUpdateCmd, tree.Spec{
		Use:     "update AGENT",
		Short:   "Save a new version of an agent",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupAgentId}},
	}))
	agentsGroupCmd.AddCommand(tree.Wrap(agentsDeleteCmd, tree.Spec{
		Use:     "delete AGENT",
		Short:   "Delete an agent, its versions and deployments",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupAgentId}},
	}))
	agentsSessionsGroupCmd.AddCommand(tree.Wrap(agentsSessionsListCmd, tree.Spec{
		Use:     "list AGENT",
		Short:   "List an agent's sessions",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupAgentId}},
		Columns: []string{"session_id", "status", "start_time", "messages_count", "agent_version"},
	}))
	agentsSessionsGroupCmd.AddCommand(tree.Wrap(agentsSessionsCreateCmd, tree.Spec{
		Use:     "create AGENT",
		Short:   "Start a session with an agent",
		Example: `meibel agents sessions create "Contract reviewer" --deployment prod
meibel agents sessions create "Contract reviewer" --version latest`,
		Args:    []tree.Arg{{Target: 0, Lookup: lookupAgentId}},
		Body: []tree.BodyFlag{
			{Name: "deployment", Field: "deployment", Kind: "string", Usage: "Run this deployment of the agent, by name."},
			{Name: "version", Field: "version", Kind: "string", Usage: "Run this version of the agent: its id, its number, or \"latest\" (the newest saved version)."},
		},
	}))
	agentsVersionsGroupCmd.AddCommand(tree.Wrap(versionsHistoryCmd, tree.Spec{
		Use:     "list AGENT",
		Short:   "List an agent's versions",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupAgentId}},
		Columns: []string{"created_at", "kind", "from_version", "to_version", "actor"},
	}))
	agentsVersionsGroupCmd.AddCommand(tree.Wrap(versionsGetCmd, tree.Spec{
		Use:     "show AGENT VERSION",
		Short:   "Show one version of an agent",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupAgentId}, {Target: 1}},
	}))
	agentsVersionsGroupCmd.AddCommand(tree.Wrap(versionsRestoreCmd, tree.Spec{
		Use:     "restore AGENT VERSION",
		Short:   "Make an earlier version current",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupAgentId}, {Target: 1}},
	}))
	agentsDeploymentsGroupCmd.AddCommand(tree.Wrap(deploymentsListCmd, tree.Spec{
		Use:     "list AGENT",
		Short:   "List an agent's deployments",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupAgentId}},
	}))
	agentsDeploymentsGroupCmd.AddCommand(tree.Wrap(deploymentsGetCmd, tree.Spec{
		Use:     "show AGENT NAME",
		Short:   "Show a deployment",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupAgentId}, {Target: 1}},
	}))
	agentsDeploymentsGroupCmd.AddCommand(tree.Wrap(deploymentsCreateCmd, tree.Spec{
		Use:     "create AGENT",
		Short:   "Deploy a version under a name",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupAgentId}},
	}))
	agentsDeploymentsGroupCmd.AddCommand(tree.Wrap(deploymentsUpdateCmd, tree.Spec{
		Use:     "update AGENT NAME",
		Short:   "Point a deployment at another version, or turn it on or off",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupAgentId}, {Target: 1}},
	}))
	agentsDeploymentsGroupCmd.AddCommand(tree.Wrap(deploymentsDeleteCmd, tree.Spec{
		Use:     "delete AGENT NAME",
		Short:   "Delete a deployment",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupAgentId}, {Target: 1}},
	}))
	agentsDeploymentsGroupCmd.AddCommand(tree.Wrap(deploymentsHistoryCmd, tree.Spec{
		Use:     "history AGENT NAME",
		Short:   "Show what a deployment pointed at, and when",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupAgentId}, {Target: 1}},
	}))
	sessionsGroupCmd.AddCommand(tree.Wrap(sessionsGetCmd, tree.Spec{
		Use:     "show SESSION-ID",
		Short:   "Show a session",
		Args:    []tree.Arg{{Target: 0}},
	}))
	sessionsGroupCmd.AddCommand(tree.Wrap(sessionsGetMessagesCmd, tree.Spec{
		Use:     "messages SESSION-ID",
		Short:   "Show a session's messages",
		Args:    []tree.Arg{{Target: 0}},
	}))
	sessionsGroupCmd.AddCommand(tree.Wrap(sessionsGetOutputsCmd, tree.Spec{
		Use:     "answers SESSION-ID",
		Short:   "Show each answer in a session, with citations",
		Args:    []tree.Arg{{Target: 0}},
	}))
	batchesGroupCmd.AddCommand(tree.Wrap(batchesListCmd, tree.Spec{
		Use:     "list",
		Short:   "List batches",
		Columns: []string{"id", "name", "mode", "created_at"},
	}))
	batchesGroupCmd.AddCommand(tree.Wrap(batchesGetByIdCmd, tree.Spec{
		Use:     "show BATCH",
		Short:   "Show a batch",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupDefinitionId}},
	}))
	batchesGroupCmd.AddCommand(tree.Wrap(batchesCreateCmd, tree.Spec{
		Use:     "create",
		Short:   "Create a batch",
	}))
	batchesGroupCmd.AddCommand(tree.Wrap(batchesUpdateByIdCmd, tree.Spec{
		Use:     "update BATCH",
		Short:   "Change a batch",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupDefinitionId}},
	}))
	batchesGroupCmd.AddCommand(tree.Wrap(batchesDeleteByIdCmd, tree.Spec{
		Use:     "delete BATCH",
		Short:   "Delete a batch",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupDefinitionId}},
	}))
	batchesGroupCmd.AddCommand(tree.Wrap(batchesExecuteCmd, tree.Spec{
		Use:     "run BATCH",
		Short:   "Run a batch",
		Example: `meibel batches run "Renewal dates"`,
		Args:    []tree.Arg{{Target: 0, Lookup: lookupDefinitionId}},
	}))
	batchesGroupCmd.AddCommand(tree.Wrap(executionsListCmd, tree.Spec{
		Use:     "runs",
		Short:   "List batch runs",
		Columns: []string{"id", "status", "total_items", "succeeded", "failed", "start_time"},
	}))
	batchesGroupCmd.AddCommand(tree.Wrap(executionsGetByIdCmd, tree.Spec{
		Use:     "status EXECUTION-ID",
		Short:   "Show a run's status",
		Args:    []tree.Arg{{Target: 0}},
	}))
	batchesGroupCmd.AddCommand(tree.Wrap(executionsListItemsCmd, tree.Spec{
		Use:     "rows EXECUTION-ID",
		Short:   "Show a run's results, row by row",
		Args:    []tree.Arg{{Target: 0}},
	}))
	batchesGroupCmd.AddCommand(tree.Wrap(executionsRetryFailedItemsCmd, tree.Spec{
		Use:     "retry EXECUTION-ID",
		Short:   "Run a run's failed rows again",
		Args:    []tree.Arg{{Target: 0}},
	}))
	batchesGroupCmd.AddCommand(tree.Wrap(executionsCancelCmd, tree.Spec{
		Use:     "cancel EXECUTION-ID",
		Short:   "Stop a run",
		Args:    []tree.Arg{{Target: 0}},
	}))
	schemasGroupCmd.AddCommand(tree.Wrap(artifactSchemasListCmd, tree.Spec{
		Use:     "list",
		Short:   "List schemas",
		Columns: []string{"id", "name", "type", "description"},
	}))
	schemasGroupCmd.AddCommand(tree.Wrap(artifactSchemasGetCmd, tree.Spec{
		Use:     "show SCHEMA",
		Short:   "Show a schema",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupArtifactId}},
	}))
	schemasGroupCmd.AddCommand(tree.Wrap(artifactSchemasCreateCmd, tree.Spec{
		Use:     "create",
		Short:   "Create a schema",
	}))
	schemasGroupCmd.AddCommand(tree.Wrap(artifactSchemasUpdateCmd, tree.Spec{
		Use:     "update SCHEMA",
		Short:   "Change a schema",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupArtifactId}},
	}))
	schemasGroupCmd.AddCommand(tree.Wrap(artifactSchemasDeleteCmd, tree.Spec{
		Use:     "delete SCHEMA",
		Short:   "Delete a schema",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupArtifactId}},
	}))
	policiesGroupCmd.AddCommand(tree.Wrap(executionPoliciesListCmd, tree.Spec{
		Use:     "list",
		Short:   "List policies",
	}))
	policiesGroupCmd.AddCommand(tree.Wrap(executionPoliciesGetCmd, tree.Spec{
		Use:     "show POLICY",
		Short:   "Show a policy",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupPolicyId}},
	}))
	policiesGroupCmd.AddCommand(tree.Wrap(executionPoliciesCreateCmd, tree.Spec{
		Use:     "create",
		Short:   "Create a policy",
	}))
	policiesGroupCmd.AddCommand(tree.Wrap(executionPoliciesUpdateCmd, tree.Spec{
		Use:     "update POLICY",
		Short:   "Change a policy",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupPolicyId}},
	}))
	policiesGroupCmd.AddCommand(tree.Wrap(executionPoliciesDeleteCmd, tree.Spec{
		Use:     "delete POLICY",
		Short:   "Delete a policy",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupPolicyId}},
	}))
}
