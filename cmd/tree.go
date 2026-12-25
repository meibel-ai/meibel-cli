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
	GroupID: "more",
}

var (
	datasourcesGroupCmd = &cobra.Command{
		Use:   "datasources",
		Short: "Data sources: the files Meibel reads, indexes and answers from",
		GroupID: "data",
	}
	documentsGroupCmd = &cobra.Command{
		Use:   "documents",
		Short: "Parse and transform single documents",
		GroupID: "data",
	}
	integrationsGroupCmd = &cobra.Command{
		Use:   "integrations",
		Short: "The systems a data source can read from",
		GroupID: "data",
	}
	agentsGroupCmd = &cobra.Command{
		Use:   "agents",
		Short: "Agents: create, deploy and run them",
		GroupID: "agents",
	}
	sessionsGroupCmd = &cobra.Command{
		Use:   "sessions",
		Short: "Read a conversation's messages and answers",
		GroupID: "agents",
	}
	batchesGroupCmd = &cobra.Command{
		Use:   "batches",
		Short: "Run an agent over many inputs",
		GroupID: "agents",
	}
	schemasGroupCmd = &cobra.Command{
		Use:   "schemas",
		Short: "Shapes for an agent's structured answers",
		GroupID: "agents",
	}
	policiesGroupCmd = &cobra.Command{
		Use:   "policies",
		Short: "What an agent may do, and what needs approval",
		GroupID: "agents",
	}
	agentsSessionsGroupCmd = &cobra.Command{
		Use:   "sessions",
		Short: "An agent's conversations",
	}
	agentsVersionsGroupCmd = &cobra.Command{
		Use:   "versions",
		Short: "An agent's saved versions",
	}
	agentsDeploymentsGroupCmd = &cobra.Command{
		Use:   "deployments",
		Short: "Named versions of an agent that applications run",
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
	}))
	integrationsGroupCmd.AddCommand(tree.Wrap(integrationsGetCmd, tree.Spec{
		Use:     "show INTEGRATION-ID",
		Short:   "Show an integration and its settings",
		Args:    []tree.Arg{{Target: 0}},
	}))
	agentsGroupCmd.AddCommand(tree.Wrap(agentsListCmd, tree.Spec{
		Use:     "list",
		Short:   "List agents",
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
	}))
	agentsSessionsGroupCmd.AddCommand(tree.Wrap(agentsSessionsCreateCmd, tree.Spec{
		Use:     "create AGENT",
		Short:   "Start a session with an agent",
		Example: `meibel agents sessions create "Contract reviewer" -d '{"deployment": "prod"}'`,
		Args:    []tree.Arg{{Target: 0, Lookup: lookupAgentId}},
	}))
	agentsVersionsGroupCmd.AddCommand(tree.Wrap(versionsHistoryCmd, tree.Spec{
		Use:     "list AGENT",
		Short:   "List an agent's versions",
		Args:    []tree.Arg{{Target: 0, Lookup: lookupAgentId}},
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

	// Previous names, hidden; each says what to use now.
	tree.Alias(rootCmd, []string{"agents", "agents-sessions", "create"}, agentsSessionsCreateCmd, "meibel agents sessions create")
	tree.Alias(rootCmd, []string{"agents", "agents-sessions", "create-by-name"}, agentsSessionsCreateByNameCmd, "meibel api agents sessions create-by-name")
	tree.Alias(rootCmd, []string{"agents", "agents-sessions", "list"}, agentsSessionsListCmd, "meibel agents sessions list")
	tree.Alias(rootCmd, []string{"agents", "agents-sessions", "send-chat-message"}, agentsSessionsSendChatMessageCmd, "meibel api agents sessions send-chat-message")
	tree.Alias(rootCmd, []string{"agents", "agents-sessions", "send-chat-message-stream"}, agentsSessionsSendChatMessageStreamCmd, "meibel api agents sessions send-chat-message-stream")
	tree.Alias(rootCmd, []string{"agents", "agents-sessions", "send-run"}, agentsSessionsSendRunCmd, "meibel api agents sessions send-run")
	tree.Alias(rootCmd, []string{"agents", "agents-sessions", "send-run-stream"}, agentsSessionsSendRunStreamCmd, "meibel api agents sessions send-run-stream")
	tree.Alias(rootCmd, []string{"agents", "deployments", "get"}, deploymentsGetCmd, "meibel agents deployments show")
	tree.Alias(rootCmd, []string{"agents", "get"}, agentsGetCmd, "meibel agents show")
	tree.Alias(rootCmd, []string{"agents", "list-versions"}, agentsListVersionsCmd, "meibel api agents list-versions")
	tree.Alias(rootCmd, []string{"agents", "publish"}, agentsPublishCmd, "meibel api agents publish")
	tree.Alias(rootCmd, []string{"agents", "versions", "get"}, versionsGetCmd, "meibel agents versions show")
	tree.Alias(rootCmd, []string{"agents", "versions", "history"}, versionsHistoryCmd, "meibel agents versions list")
	tree.Alias(rootCmd, []string{"artifact-schemas", "create"}, artifactSchemasCreateCmd, "meibel schemas create")
	tree.Alias(rootCmd, []string{"artifact-schemas", "delete"}, artifactSchemasDeleteCmd, "meibel schemas delete")
	tree.Alias(rootCmd, []string{"artifact-schemas", "get"}, artifactSchemasGetCmd, "meibel schemas show")
	tree.Alias(rootCmd, []string{"artifact-schemas", "list"}, artifactSchemasListCmd, "meibel schemas list")
	tree.Alias(rootCmd, []string{"artifact-schemas", "update"}, artifactSchemasUpdateCmd, "meibel schemas update")
	tree.Alias(rootCmd, []string{"batches", "delete-by-id"}, batchesDeleteByIdCmd, "meibel batches delete")
	tree.Alias(rootCmd, []string{"batches", "execute"}, batchesExecuteCmd, "meibel batches run")
	tree.Alias(rootCmd, []string{"batches", "executions", "cancel"}, executionsCancelCmd, "meibel batches cancel")
	tree.Alias(rootCmd, []string{"batches", "executions", "create"}, executionsCreateCmd, "meibel api batches executions create")
	tree.Alias(rootCmd, []string{"batches", "executions", "get-by-id"}, executionsGetByIdCmd, "meibel batches status")
	tree.Alias(rootCmd, []string{"batches", "executions", "get-realtime-progress"}, executionsGetRealtimeProgressCmd, "meibel api batches executions get-realtime-progress")
	tree.Alias(rootCmd, []string{"batches", "executions", "list"}, executionsListCmd, "meibel batches runs")
	tree.Alias(rootCmd, []string{"batches", "executions", "list-items"}, executionsListItemsCmd, "meibel batches rows")
	tree.Alias(rootCmd, []string{"batches", "executions", "retry-failed-items"}, executionsRetryFailedItemsCmd, "meibel batches retry")
	tree.Alias(rootCmd, []string{"batches", "get-by-catalog-urn"}, batchesGetByCatalogUrnCmd, "meibel api batches get-by-catalog-urn")
	tree.Alias(rootCmd, []string{"batches", "get-by-id"}, batchesGetByIdCmd, "meibel batches show")
	tree.Alias(rootCmd, []string{"batches", "list-versions"}, batchesListVersionsCmd, "meibel api batches list-versions")
	tree.Alias(rootCmd, []string{"batches", "update-by-id"}, batchesUpdateByIdCmd, "meibel batches update")
	tree.Alias(rootCmd, []string{"confidence-scoring", "get-agent-session-summary"}, confidenceScoringGetAgentSessionScoringSummaryCmd, "meibel api confidence-scoring get-agent-session-summary")
	tree.Alias(rootCmd, []string{"confidence-scoring", "get-agent-summary"}, confidenceScoringGetAgentScoringSummaryCmd, "meibel api confidence-scoring get-agent-summary")
	tree.Alias(rootCmd, []string{"confidence-scoring", "get-job"}, confidenceScoringGetScoringJobCmd, "meibel api confidence-scoring get-job")
	tree.Alias(rootCmd, []string{"confidence-scoring", "list-jobs"}, confidenceScoringListScoringJobsCmd, "meibel api confidence-scoring list-jobs")
	tree.Alias(rootCmd, []string{"datasources", "data-elements", "delete"}, dataElementsDeleteCmd, "meibel api datasources data-elements delete")
	tree.Alias(rootCmd, []string{"datasources", "data-elements", "get"}, dataElementsGetCmd, "meibel api datasources data-elements get")
	tree.Alias(rootCmd, []string{"datasources", "data-elements", "list"}, dataElementsListCmd, "meibel datasources files")
	tree.Alias(rootCmd, []string{"datasources", "data-elements", "search"}, dataElementsSearchCmd, "meibel datasources search")
	tree.Alias(rootCmd, []string{"datasources", "data-elements", "update"}, dataElementsUpdateCmd, "meibel api datasources data-elements update")
	tree.Alias(rootCmd, []string{"datasources", "downloads", "create-job"}, downloadsCreateJobCmd, "meibel api datasources downloads create-job")
	tree.Alias(rootCmd, []string{"datasources", "downloads", "file"}, downloadsDownloadFileCmd, "meibel api datasources downloads file")
	tree.Alias(rootCmd, []string{"datasources", "downloads", "process"}, downloadsProcessCmd, "meibel api datasources downloads process")
	tree.Alias(rootCmd, []string{"datasources", "downloads", "stream-progress"}, downloadsStreamProgressCmd, "meibel api datasources downloads stream-progress")
	tree.Alias(rootCmd, []string{"datasources", "file-uploads", "and-list-content"}, fileUploadsUploadAndListContentCmd, "meibel api datasources file-uploads and-list-content")
	tree.Alias(rootCmd, []string{"datasources", "file-uploads", "content"}, fileUploadsUploadContentCmd, "meibel api datasources file-uploads content")
	tree.Alias(rootCmd, []string{"datasources", "file-uploads", "get"}, fileUploadsGetUploadCmd, "meibel api datasources file-uploads get")
	tree.Alias(rootCmd, []string{"datasources", "file-uploads", "list"}, fileUploadsListUploadsCmd, "meibel datasources uploads")
	tree.Alias(rootCmd, []string{"datasources", "file-uploads", "list-content"}, fileUploadsListContentCmd, "meibel api datasources file-uploads list-content")
	tree.Alias(rootCmd, []string{"datasources", "file-uploads", "stream-progress"}, fileUploadsStreamUploadProgressCmd, "meibel api datasources file-uploads stream-progress")
	tree.Alias(rootCmd, []string{"datasources", "get"}, datasourcesGetCmd, "meibel datasources show")
	tree.Alias(rootCmd, []string{"datasources", "ingest", "get-status"}, ingestGetStatusCmd, "meibel datasources status")
	tree.Alias(rootCmd, []string{"datasources", "ingest", "list-run-files"}, ingestListRunFilesCmd, "meibel api datasources ingest list-run-files")
	tree.Alias(rootCmd, []string{"datasources", "ingest", "list-runs"}, ingestListRunsCmd, "meibel datasources runs")
	tree.Alias(rootCmd, []string{"datasources", "ingest", "trigger"}, ingestTriggerCmd, "meibel datasources index")
	tree.Alias(rootCmd, []string{"datasources", "tables", "list"}, tablesListCmd, "meibel api datasources tables list")
	tree.Alias(rootCmd, []string{"datasources", "tables", "list-columns"}, tablesListColumnsCmd, "meibel api datasources tables list-columns")
	tree.Alias(rootCmd, []string{"datasources", "tables", "update-column-descriptions"}, tablesUpdateColumnDescriptionsCmd, "meibel api datasources tables update-column-descriptions")
	tree.Alias(rootCmd, []string{"datasources", "tables", "update-descriptions"}, tablesUpdateDescriptionsCmd, "meibel api datasources tables update-descriptions")
	tree.Alias(rootCmd, []string{"documents", "download-deep-transform-artifact"}, documentsDownloadDeepTransformArtifactCmd, "meibel api documents download-deep-transform-artifact")
	tree.Alias(rootCmd, []string{"documents", "get-deep-transform-status"}, documentsGetDeepTransformStatusCmd, "meibel api documents get-deep-transform-status")
	tree.Alias(rootCmd, []string{"documents", "get-result"}, documentsGetResultCmd, "meibel documents result")
	tree.Alias(rootCmd, []string{"documents", "get-status"}, documentsGetStatusCmd, "meibel documents status")
	tree.Alias(rootCmd, []string{"documents", "get-structured-result"}, documentsGetStructuredResultCmd, "meibel api documents get-structured-result")
	tree.Alias(rootCmd, []string{"documents", "list-children"}, documentsListChildrenCmd, "meibel api documents list-children")
	tree.Alias(rootCmd, []string{"documents", "list-deep-transforms"}, documentsListDeepTransformsCmd, "meibel api documents list-deep-transforms")
	tree.Alias(rootCmd, []string{"documents", "move"}, documentsMoveCmd, "meibel api documents move")
	tree.Alias(rootCmd, []string{"documents", "process"}, documentsProcessCmd, "meibel api documents process")
	tree.Alias(rootCmd, []string{"documents", "stream-trace"}, documentsStreamTraceCmd, "meibel api documents stream-trace")
	tree.Alias(rootCmd, []string{"documents", "submit-deep-transform"}, documentsSubmitDeepTransformCmd, "meibel api documents submit-deep-transform")
	tree.Alias(rootCmd, []string{"documents", "submit-deep-transform-from"}, documentsSubmitDeepTransformFromCmd, "meibel api documents submit-deep-transform-from")
	tree.Alias(rootCmd, []string{"documents", "submit-transform"}, documentsSubmitTransformCmd, "meibel api documents submit-transform")
	tree.Alias(rootCmd, []string{"execution-policies", "create"}, executionPoliciesCreateCmd, "meibel policies create")
	tree.Alias(rootCmd, []string{"execution-policies", "delete"}, executionPoliciesDeleteCmd, "meibel policies delete")
	tree.Alias(rootCmd, []string{"execution-policies", "get"}, executionPoliciesGetCmd, "meibel policies show")
	tree.Alias(rootCmd, []string{"execution-policies", "list"}, executionPoliciesListCmd, "meibel policies list")
	tree.Alias(rootCmd, []string{"execution-policies", "update"}, executionPoliciesUpdateCmd, "meibel policies update")
	tree.Alias(rootCmd, []string{"integrations", "get"}, integrationsGetCmd, "meibel integrations show")
	tree.Alias(rootCmd, []string{"metadata-model-catalog", "get-entry"}, metadataModelCatalogGetEntryCmd, "meibel api metadata-model-catalog get-entry")
	tree.Alias(rootCmd, []string{"metadata-model-catalog", "list"}, metadataModelCatalogListCmd, "meibel api metadata-model-catalog list")
	tree.Alias(rootCmd, []string{"sessions", "get"}, sessionsGetCmd, "meibel sessions show")
	tree.Alias(rootCmd, []string{"sessions", "get-messages"}, sessionsGetMessagesCmd, "meibel sessions messages")
	tree.Alias(rootCmd, []string{"sessions", "get-outputs"}, sessionsGetOutputsCmd, "meibel sessions answers")
}
