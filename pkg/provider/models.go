package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

const (
	DataRobotUserNameEnvVar     string = "DATAROBOT_USERNAME"
	DatarobotUserIDEnvVar       string = "DATAROBOT_USER_ID"
	DataRobotApiKeyEnvVar       string = "DATAROBOT_API_TOKEN"
	DataRobotEndpointEnvVar     string = "DATAROBOT_ENDPOINT"
	DataRobotTraceContextEnvVar string = "DATAROBOT_TRACE_CONTEXT"
	DataRobotDebugEnvVar        string = "DATAROBOT_DEBUG"
	TimeoutMinutesEnvVar        string = "DATAROBOT_TIMEOUT_MINUTES"
	UserAgent                   string = "DataRobotTerraformClient"

	PromptRuntimeParameterName string = "PROMPT_COLUMN_NAME"
)

// NotebookResourceModel describes the notebook resource.
type NotebookResourceModel struct {
	ID        types.String `tfsdk:"id"`
	Name      types.String `tfsdk:"name"`
	FilePath  types.String `tfsdk:"file_path"`
	FileHash  types.String `tfsdk:"file_hash"`
	UseCaseID types.String `tfsdk:"use_case_id"`
	URL       types.String `tfsdk:"url"`
}

// UseCaseResourceModel describes the resource data model.
type UseCaseResourceModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
}

// MemorySpaceResourceModel describes the memory space resource.
type MemorySpaceResourceModel struct {
	ID                 types.String `tfsdk:"id"`
	Description        types.String `tfsdk:"description"`
	LLMModelName       types.String `tfsdk:"llm_model_name"`
	LLMBaseURL         types.String `tfsdk:"llm_base_url"`
	CustomInstructions types.String `tfsdk:"custom_instructions"`
}

// RemoteRepositoryResourceModel describes the remote repository resource.
type RemoteRepositoryResourceModel struct {
	ID                  types.String `tfsdk:"id"`
	Name                types.String `tfsdk:"name"`
	Description         types.String `tfsdk:"description"`
	Location            types.String `tfsdk:"location"`
	SourceType          types.String `tfsdk:"source_type"`
	PersonalAccessToken types.String `tfsdk:"personal_access_token"`

	// optional fields for S3 remote repositories
	AWSAccessKeyID     types.String `tfsdk:"aws_access_key_id"`
	AWSSecretAccessKey types.String `tfsdk:"aws_secret_access_key"`
	AWSSessionToken    types.String `tfsdk:"aws_session_token"`
}

// DatasetFromFileResourceModel describes the datasource uploaded from a file.
type DatasetFromFileResourceModel struct {
	ID         types.String   `tfsdk:"id"`
	FilePath   types.String   `tfsdk:"file_path"`
	FileHash   types.String   `tfsdk:"file_hash"`
	Name       types.String   `tfsdk:"name"`
	UseCaseIDs []types.String `tfsdk:"use_case_ids"`
}

type DatasetFromURLResourceModel struct {
	ID         types.String   `tfsdk:"id"`
	URL        types.String   `tfsdk:"url"`
	Name       types.String   `tfsdk:"name"`
	UseCaseIDs []types.String `tfsdk:"use_case_ids"`
}

type DatasetFromDatasourceResourceModel struct {
	ID                        types.String   `tfsdk:"id"`
	DataSourceID              types.String   `tfsdk:"data_source_id"`
	CredentialID              types.String   `tfsdk:"credential_id"`
	DoSnapshot                types.Bool     `tfsdk:"do_snapshot"`
	PersistDataAfterIngestion types.Bool     `tfsdk:"persist_data_after_ingestion"`
	UseKerberos               types.Bool     `tfsdk:"use_kerberos"`
	SampleSizeRows            types.Int64    `tfsdk:"sample_size_rows"`
	Categories                []types.String `tfsdk:"categories"`
	UseCaseIDs                []types.String `tfsdk:"use_case_ids"`
}

// DatastoreResourceModel describes the datastore resource.
type DatastoreResourceModel struct {
	ID            types.String `tfsdk:"id"`
	DataStoreType types.String `tfsdk:"data_store_type"`
	CanonicalName types.String `tfsdk:"canonical_name"`
	DriverID      types.String `tfsdk:"driver_id"`
	JDBCUrl       types.String `tfsdk:"jdbc_url"`
	Fields        []types.Map  `tfsdk:"fields"`
	ConnectorID   types.String `tfsdk:"connector_id"`
}

// DatasourceResourceModel describes the datasource resource.
type DatasourceResourceModel struct {
	ID             types.String          `tfsdk:"id"`
	DataSourceType types.String          `tfsdk:"data_source_type"`
	CanonicalName  types.String          `tfsdk:"canonical_name"`
	Params         DatasourceParamsModel `tfsdk:"params"`
}

type DatasourceParamsModel struct {
	DataStoreID     types.String `tfsdk:"data_store_id"`
	Table           types.String `tfsdk:"table"`
	Schema          types.String `tfsdk:"schema"`
	PartitionColumn types.String `tfsdk:"partition_column"`
	Query           types.String `tfsdk:"query"`
	FetchSize       types.Int64  `tfsdk:"fetch_size"`
	Path            types.String `tfsdk:"path"`
	Catalog         types.String `tfsdk:"catalog"`
}

// VectorDatabaseResourceModel describes a vector database.
type VectorDatabaseResourceModel struct {
	ID                 types.String             `tfsdk:"id"`
	Version            types.Int64              `tfsdk:"version"`
	Name               types.String             `tfsdk:"name"`
	UseCaseID          types.String             `tfsdk:"use_case_id"`
	DatasetID          types.String             `tfsdk:"dataset_id"`
	ChunkingParameters *ChunkingParametersModel `tfsdk:"chunking_parameters"`
}

// ChunkingParametersModel represents the chunking parameters nested attribute.
type ChunkingParametersModel struct {
	EmbeddingModel         types.String `tfsdk:"embedding_model"`
	ChunkOverlapPercentage types.Int64  `tfsdk:"chunk_overlap_percentage"`
	ChunkSize              types.Int64  `tfsdk:"chunk_size"`
	ChunkingMethod         types.String `tfsdk:"chunking_method"`
	IsSeparatorRegex       types.Bool   `tfsdk:"is_separator_regex"`
	// types.List (not []types.String) so it can hold the framework's Unknown state.
	Separators     types.List `tfsdk:"separators"`
	CustomChunking types.Bool `tfsdk:"custom_chunking"`
}

// CustomModelFromVectorDatabaseResourceModel describes a custom model packaged from a vector database.
type CustomModelFromVectorDatabaseResourceModel struct {
	ID                  types.String `tfsdk:"id"`
	VersionID           types.String `tfsdk:"version_id"`
	VectorDatabaseID    types.String `tfsdk:"vector_database_id"`
	Name                types.String `tfsdk:"name"`
	Description         types.String `tfsdk:"description"`
	ResourceBundleID    types.String `tfsdk:"resource_bundle_id"`
	Replicas            types.Int64  `tfsdk:"replicas"`
	NetworkEgressPolicy types.String `tfsdk:"network_egress_policy"`
	MemoryMB            types.Int64  `tfsdk:"memory_mb"`
}

// PlaygroundResourceModel describes the playground associated to a use case.
type PlaygroundResourceModel struct {
	ID             types.String `tfsdk:"id"`
	Name           types.String `tfsdk:"name"`
	Description    types.String `tfsdk:"description"`
	UseCaseID      types.String `tfsdk:"use_case_id"`
	PlaygroundType types.String `tfsdk:"playground_type"`
}

// LLMBlueprintResourceModel describes the LLM blueprint resource.
type LLMBlueprintResourceModel struct {
	ID                     types.String            `tfsdk:"id"`
	Name                   types.String            `tfsdk:"name"`
	Description            types.String            `tfsdk:"description"`
	PlaygroundID           types.String            `tfsdk:"playground_id"`
	VectorDatabaseID       types.String            `tfsdk:"vector_database_id"`
	VectorDatabaseSettings *VectorDatabaseSettings `tfsdk:"vector_database_settings"`
	LLMID                  types.String            `tfsdk:"llm_id"`
	LLMSettings            *LLMSettings            `tfsdk:"llm_settings"`
	PromptType             types.String            `tfsdk:"prompt_type"`
	CustomModelLLMSettings *CustomModelLLMSettings `tfsdk:"custom_model_llm_settings"`
}

type VectorDatabaseSettings struct {
	MaxDocumentsRetrievedPerPrompt types.Int64 `tfsdk:"max_documents_retrieved_per_prompt"`
	MaxTokens                      types.Int64 `tfsdk:"max_tokens"`
}

type LLMSettings struct {
	MaxCompletionLength types.Int64   `tfsdk:"max_completion_length"`
	Temperature         types.Float64 `tfsdk:"temperature"`
	TopP                types.Float64 `tfsdk:"top_p"`
	SystemPrompt        types.String  `tfsdk:"system_prompt"`
	CustomModelID       types.String  `tfsdk:"custom_model_id"`
}

type CustomModelLLMSettings struct {
	ExternalLLMContextSize types.Int64  `tfsdk:"external_llm_context_size"`
	SystemPrompt           types.String `tfsdk:"system_prompt"`
	ValidationID           types.String `tfsdk:"validation_id"`
}

// ModelResourceModel describes the custom model resource.
type CustomModelResourceModel struct {
	ID                             types.String                    `tfsdk:"id"`
	VersionID                      types.String                    `tfsdk:"version_id"`
	Name                           types.String                    `tfsdk:"name"`
	Description                    types.String                    `tfsdk:"description"`
	SourceLLMBlueprintID           types.String                    `tfsdk:"source_llm_blueprint_id"`
	BaseEnvironmentID              types.String                    `tfsdk:"base_environment_id"`
	BaseEnvironmentVersionID       types.String                    `tfsdk:"base_environment_version_id"`
	RuntimeParameterValues         types.List                      `tfsdk:"runtime_parameter_values"`
	SourceRemoteRepositories       []SourceRemoteRepository        `tfsdk:"source_remote_repositories"`
	FolderPath                     types.String                    `tfsdk:"folder_path"`
	FolderPathHash                 types.String                    `tfsdk:"folder_path_hash"`
	Files                          types.Dynamic                   `tfsdk:"files"`
	FilesHashes                    types.List                      `tfsdk:"files_hashes"`
	TargetName                     types.String                    `tfsdk:"target_name"`
	TargetType                     types.String                    `tfsdk:"target_type"`
	PositiveClassLabel             types.String                    `tfsdk:"positive_class_label"`
	NegativeClassLabel             types.String                    `tfsdk:"negative_class_label"`
	PredictionThreshold            types.Float64                   `tfsdk:"prediction_threshold"`
	Language                       types.String                    `tfsdk:"language"`
	IsProxy                        types.Bool                      `tfsdk:"is_proxy"`
	ClassLabels                    []types.String                  `tfsdk:"class_labels"`
	ClassLabelsFile                types.String                    `tfsdk:"class_labels_file"`
	DeploymentsCount               types.Int64                     `tfsdk:"deployments_count"`
	GuardConfigurations            []GuardConfiguration            `tfsdk:"guard_configurations"`
	OverallModerationConfiguration *OverallModerationConfiguration `tfsdk:"overall_moderation_configuration"`
	TrainingDatasetID              types.String                    `tfsdk:"training_dataset_id"`
	TrainingDatasetVersionID       types.String                    `tfsdk:"training_dataset_version_id"`
	TrainingDatasetName            types.String                    `tfsdk:"training_dataset_name"`
	TrainingDataPartitionColumn    types.String                    `tfsdk:"training_data_partition_column"`
	MemoryMB                       types.Int64                     `tfsdk:"memory_mb"`
	Replicas                       types.Int64                     `tfsdk:"replicas"`
	NetworkAccess                  types.String                    `tfsdk:"network_access"`
	ResourceBundleID               types.String                    `tfsdk:"resource_bundle_id"`
	UseCaseIDs                     []types.String                  `tfsdk:"use_case_ids"`
	Tags                           types.Set                       `tfsdk:"tags"`
}

type FileTuple struct {
	LocalPath   string
	PathInModel string
}

type RuntimeParameterValue struct {
	Key   types.String `json:"key" tfsdk:"key"`
	Type  types.String `json:"type" tfsdk:"type"`
	Value types.String `json:"value" tfsdk:"value"`
}

type SourceRemoteRepository struct {
	ID          types.String   `tfsdk:"id"`
	Ref         types.String   `tfsdk:"ref"`
	SourcePaths []types.String `tfsdk:"source_paths"`
}

type GuardConfiguration struct {
	TemplateName          types.String           `tfsdk:"template_name"`
	Name                  types.String           `tfsdk:"name"`
	Stages                []types.String         `tfsdk:"stages"`
	Intervention          GuardIntervention      `tfsdk:"intervention"`
	DeploymentID          types.String           `tfsdk:"deployment_id"`
	InputColumnName       types.String           `tfsdk:"input_column_name"`
	OutputColumnName      types.String           `tfsdk:"output_column_name"`
	OpenAICredential      types.String           `tfsdk:"openai_credential"`
	OpenAIApiBase         types.String           `tfsdk:"openai_api_base"`
	OpenAIDeploymentID    types.String           `tfsdk:"openai_deployment_id"`
	LlmType               types.String           `tfsdk:"llm_type"`
	NemoInfo              *NemoInfo              `tfsdk:"nemo_info"`
	AdditionalGuardConfig *AdditionalGuardConfig `tfsdk:"additional_guard_config"`
}

type GuardIntervention struct {
	Action    types.String `tfsdk:"action"`
	Condition types.String `tfsdk:"condition"`
	Message   types.String `tfsdk:"message"`
}

type GuardCondition struct {
	Comparand  types.Float64 `tfsdk:"comparand"`
	Comparator types.String  `tfsdk:"comparator"`
}

type NemoInfo struct {
	Actions      types.String `tfsdk:"actions"`
	BlockedTerms types.String `tfsdk:"blocked_terms"`
	LlmPrompts   types.String `tfsdk:"llm_prompts"`
	MainConfig   types.String `tfsdk:"main_config"`
	RailsConfig  types.String `tfsdk:"rails_config"`
}

type OverallModerationConfiguration struct {
	TimeoutSec    types.Int64  `tfsdk:"timeout_sec"`
	TimeoutAction types.String `tfsdk:"timeout_action"`
}

type AdditionalGuardConfig struct {
	Cost GuardCostInfo `tfsdk:"cost"`
}

type GuardCostInfo struct {
	Currency    types.String  `tfsdk:"currency"`
	InputPrice  types.Float64 `tfsdk:"input_price"`
	InputUnit   types.Int64   `tfsdk:"input_unit"`
	OutputPrice types.Float64 `tfsdk:"output_price"`
	OutputUnit  types.Int64   `tfsdk:"output_unit"`
}

// CustomModelLLMValidationResourceModel describes the custom model LLM validation resource.
type CustomModelLLMValidationResourceModel struct {
	ID                types.String `tfsdk:"id"`
	DeploymentID      types.String `tfsdk:"deployment_id"`
	ModelID           types.String `tfsdk:"model_id"`
	Name              types.String `tfsdk:"name"`
	PredictionTimeout types.Int64  `tfsdk:"prediction_timeout"`
	PromptColumnName  types.String `tfsdk:"prompt_column_name"`
	TargetColumnName  types.String `tfsdk:"target_column_name"`
	ChatModelID       types.String `tfsdk:"chat_model_id"`
	UseCaseID         types.String `tfsdk:"use_case_id"`
}

// CustomJobResourceModel describes the custom job resource.
type CustomJobResourceModel struct {
	ID                     types.String  `tfsdk:"id"`
	Name                   types.String  `tfsdk:"name"`
	Description            types.String  `tfsdk:"description"`
	JobType                types.String  `tfsdk:"job_type"`
	EnvironmentID          types.String  `tfsdk:"environment_id"`
	EnvironmentVersionID   types.String  `tfsdk:"environment_version_id"`
	RuntimeParameterValues types.List    `tfsdk:"runtime_parameter_values"`
	FolderPath             types.String  `tfsdk:"folder_path"`
	FolderPathHash         types.String  `tfsdk:"folder_path_hash"`
	Files                  types.Dynamic `tfsdk:"files"`
	FilesHashes            types.List    `tfsdk:"files_hashes"`
	EgressNetworkPolicy    types.String  `tfsdk:"egress_network_policy"`
	ResourceBundleID       types.String  `tfsdk:"resource_bundle_id"`
	Schedule               *Schedule     `tfsdk:"schedule"`
	ScheduleID             types.String  `tfsdk:"schedule_id"`
}

type CustomMetricJobResourceModel struct {
	ID                     types.String  `tfsdk:"id"`
	Name                   types.String  `tfsdk:"name"`
	Description            types.String  `tfsdk:"description"`
	EnvironmentID          types.String  `tfsdk:"environment_id"`
	EnvironmentVersionID   types.String  `tfsdk:"environment_version_id"`
	RuntimeParameterValues types.List    `tfsdk:"runtime_parameter_values"`
	FolderPath             types.String  `tfsdk:"folder_path"`
	FolderPathHash         types.String  `tfsdk:"folder_path_hash"`
	Files                  types.Dynamic `tfsdk:"files"`
	FilesHashes            types.List    `tfsdk:"files_hashes"`
	EgressNetworkPolicy    types.String  `tfsdk:"egress_network_policy"`
	ResourceBundleID       types.String  `tfsdk:"resource_bundle_id"`
	Directionality         types.String  `tfsdk:"directionality"`
	Units                  types.String  `tfsdk:"units"`
	Type                   types.String  `tfsdk:"type"`
	TimeStep               types.String  `tfsdk:"time_step"`
	IsModelSpecific        types.Bool    `tfsdk:"is_model_specific"`
}

type CustomMetricFromJobResourceModel struct {
	ID                 types.String             `tfsdk:"id"`
	DeploymentID       types.String             `tfsdk:"deployment_id"`
	CustomJobID        types.String             `tfsdk:"custom_job_id"`
	Name               types.String             `tfsdk:"name"`
	Description        types.String             `tfsdk:"description"`
	BaselineValue      types.Float64            `tfsdk:"baseline_value"`
	Timestamp          *MetricTimestampSpoofing `tfsdk:"timestamp"`
	Value              *ColumnNameValue         `tfsdk:"value"`
	Batch              *ColumnNameValue         `tfsdk:"batch"`
	SampleCount        *ColumnNameValue         `tfsdk:"sample_count"`
	Schedule           *Schedule                `tfsdk:"schedule"`
	ParameterOverrides types.List               `tfsdk:"parameter_overrides"`
}

type CustomMetricResourceModel struct {
	ID              types.String             `tfsdk:"id"`
	DeploymentID    types.String             `tfsdk:"deployment_id"`
	Name            types.String             `tfsdk:"name"`
	Description     types.String             `tfsdk:"description"`
	Directionality  types.String             `tfsdk:"directionality"`
	Units           types.String             `tfsdk:"units"`
	Type            types.String             `tfsdk:"type"`
	IsModelSpecific types.Bool               `tfsdk:"is_model_specific"`
	IsGeospatial    types.Bool               `tfsdk:"is_geospatial"`
	BaselineValue   types.Float64            `tfsdk:"baseline_value"`
	Timestamp       *MetricTimestampSpoofing `tfsdk:"timestamp"`
	Value           *ColumnNameValue         `tfsdk:"value"`
	SampleCount     *ColumnNameValue         `tfsdk:"sample_count"`
	Batch           *ColumnNameValue         `tfsdk:"batch"`

	GeospatialSegmentAttribute types.String `tfsdk:"geospatial_segment_attribute"`
}

type MetricTimestampSpoofing struct {
	ColumnName types.String `tfsdk:"column_name"`
	TimeFormat types.String `tfsdk:"time_format"`
}

type ColumnNameValue struct {
	ColumnName types.String `tfsdk:"column_name"`
}

// RegisteredModelResourceModel describes the registered model resource.
type RegisteredModelResourceModel struct {
	ID                   types.String   `tfsdk:"id"`
	VersionID            types.String   `tfsdk:"version_id"`
	VersionName          types.String   `tfsdk:"version_name"`
	Name                 types.String   `tfsdk:"name"`
	Description          types.String   `tfsdk:"description"`
	CustomModelVersionId types.String   `tfsdk:"custom_model_version_id"`
	UseCaseIDs           []types.String `tfsdk:"use_case_ids"`
	Tags                 types.Set      `tfsdk:"tags"`
}

type RegisteredModelFromLeaderboardResourceModel struct {
	ID                            types.String   `tfsdk:"id"`
	VersionID                     types.String   `tfsdk:"version_id"`
	VersionName                   types.String   `tfsdk:"version_name"`
	Name                          types.String   `tfsdk:"name"`
	Description                   types.String   `tfsdk:"description"`
	ModelID                       types.String   `tfsdk:"model_id"`
	PredictionThreshold           types.Float64  `tfsdk:"prediction_threshold"`
	ComputeAllTsIntervals         types.Bool     `tfsdk:"compute_all_ts_intervals"`
	DistributionPredictionModelID types.String   `tfsdk:"distribution_prediction_model_id"`
	UseCaseIDs                    []types.String `tfsdk:"use_case_ids"`
}

type RegisteredModelFromExternalResourceModel struct {
	ID                   types.String                 `tfsdk:"id"`
	VersionID            types.String                 `tfsdk:"version_id"`
	VersionName          types.String                 `tfsdk:"version_name"`
	Name                 types.String                 `tfsdk:"name"`
	Description          types.String                 `tfsdk:"description"`
	ModelID              types.String                 `tfsdk:"model_id"`
	Target               *ExternalModelTarget         `tfsdk:"target"`
	ModelDescription     *ExternalModelDescription    `tfsdk:"model_description"`
	Datasets             *ExternalModelDatasets       `tfsdk:"datasets"`
	Timeseries           *ExternalModelTimeseries     `tfsdk:"timeseries"`
	TextGeneration       *ExternalModelTextGeneration `tfsdk:"text_generation"`
	GeospatialMonitoring *ExternalModelGeospatial     `tfsdk:"geospatial_monitoring"`
	UseCaseIDs           []types.String               `tfsdk:"use_case_ids"`
	Tags                 types.Set                    `tfsdk:"tags"`
}

type ExternalModelTarget struct {
	Type                          types.String   `tfsdk:"type"`
	Name                          types.String   `tfsdk:"name"`
	ClassNames                    []types.String `tfsdk:"class_names"`
	PredictionThreshold           types.Float64  `tfsdk:"prediction_threshold"`
	PredictionProbabilitiesColumn types.String   `tfsdk:"prediction_probabilities_column"`
}

type ExternalModelDescription struct {
	ModelName            types.String `tfsdk:"model_name"`
	Description          types.String `tfsdk:"description"`
	Location             types.String `tfsdk:"location"`
	BuildEnvironmentType types.String `tfsdk:"build_environment_type"`
}

type ExternalModelDatasets struct {
	TrainingDataCatalogID        types.String `tfsdk:"training_data_catalog_id"`
	TrainingDataCatalogVersionID types.String `tfsdk:"training_data_catalog_version_id"`
	HoldoutDataCatalogID         types.String `tfsdk:"holdout_data_catalog_id"`
	HoldoutDataCatalogVersionID  types.String `tfsdk:"holdout_data_catalog_version_id"`
}

type ExternalModelTimeseries struct {
	DatetimeColumnName                    types.String  `tfsdk:"datetime_column_name"`
	DatetimeColumnFormat                  types.String  `tfsdk:"datetime_column_format"`
	ForecastPointColumnName               types.String  `tfsdk:"forecast_point_column_name"`
	ForecastDistanceColumnName            types.String  `tfsdk:"forecast_distance_column_name"`
	ForecastDistancesTimeUnit             types.String  `tfsdk:"forecast_distances_time_unit"`
	ForecastDistances                     []types.Int64 `tfsdk:"forecast_distances"`
	SeriesColumnName                      types.String  `tfsdk:"series_column_name"`
	FeatureDerivationWindowStart          types.Int64   `tfsdk:"feature_derivation_window_start"`
	FeatureDerivationWindowEnd            types.Int64   `tfsdk:"feature_derivation_window_end"`
	EffectiveFeatureDerivationWindowStart types.Int64   `tfsdk:"effective_feature_derivation_window_start"`
	EffectiveFeatureDerivationWindowEnd   types.Int64   `tfsdk:"effective_feature_derivation_window_end"`
	IsCrossSeries                         types.Bool    `tfsdk:"is_cross_series"`
	IsNewSeriesSupport                    types.Bool    `tfsdk:"is_new_series_support"`
	IsTraditionalTimeSeries               types.Bool    `tfsdk:"is_traditional_time_series"`
}

type ExternalModelTextGeneration struct {
	Prompt types.String `tfsdk:"prompt"`
}

type ExternalModelGeospatial struct {
	PrimaryLocationColumn types.String `tfsdk:"primary_location_column"`
}

type Tag struct {
	Name  types.String `tfsdk:"name"`
	Value types.String `tfsdk:"value"`
}

// GlobalModelDataSourceModel describes the global model data source resource.
type GlobalModelDataSourceModel struct {
	Name      types.String `tfsdk:"name"`
	ID        types.String `tfsdk:"id"`
	VersionID types.String `tfsdk:"version_id"`
}

// PredictionEnvironmentResourceModel describes the prediction environment resource.
type PredictionEnvironmentResourceModel struct {
	ID                     types.String   `tfsdk:"id"`
	Name                   types.String   `tfsdk:"name"`
	Platform               types.String   `tfsdk:"platform"`
	Description            types.String   `tfsdk:"description"`
	SupportedModelFormats  []types.String `tfsdk:"supported_model_formats"`
	BatchJobsPriority      types.String   `tfsdk:"batch_jobs_priority"`
	BatchJobsMaxConcurrent types.Int64    `tfsdk:"batch_jobs_max_concurrent"`
	ManagedBy              types.String   `tfsdk:"managed_by"`
	CredentialID           types.String   `tfsdk:"credential_id"`
	DatastoreID            types.String   `tfsdk:"datastore_id"`
}

// DeploymentResourceModel describes the deployment resource.
type DeploymentResourceModel struct {
	ID                       types.String   `tfsdk:"id"`
	Label                    types.String   `tfsdk:"label"`
	RegisteredModelVersionID types.String   `tfsdk:"registered_model_version_id"`
	PredictionEnvironmentID  types.String   `tfsdk:"prediction_environment_id"`
	Importance               types.String   `tfsdk:"importance"`
	RuntimeParameterValues   types.List     `tfsdk:"runtime_parameter_values"`
	UseCaseIDs               []types.String `tfsdk:"use_case_ids"`

	// settings
	PredictionsByForecastDateSettings *PredictionsByForecastDateSettings `tfsdk:"predictions_by_forecast_date_settings"`
	ChallengerModelsSettings          *BasicDeploymentSetting            `tfsdk:"challenger_models_settings"`
	SegmentAnalysisSettings           *SegmentAnalysisSettings           `tfsdk:"segment_analysis_settings"`
	BiasAndFairnessSettings           *BiasAndFairnessSettings           `tfsdk:"bias_and_fairness_settings"`
	ChallengerReplaySettings          *BasicDeploymentSetting            `tfsdk:"challenger_replay_settings"`
	BatchMonitoringSettings           *BasicDeploymentSetting            `tfsdk:"batch_monitoring_settings"`
	DriftTrackingSettings             *DriftTrackingSettings             `tfsdk:"drift_tracking_settings"`
	AssociationIDSettings             *AssociationIDSettings             `tfsdk:"association_id_settings"`
	PredictionsDataCollectionSettings *BasicDeploymentSetting            `tfsdk:"predictions_data_collection_settings"`
	PredictionWarningSettings         *PredictionWarningSettings         `tfsdk:"prediction_warning_settings"`
	PredictionIntervalsSettings       *PredictionIntervalsSettings       `tfsdk:"prediction_intervals_settings"`
	HealthSettings                    *HealthSettings                    `tfsdk:"health_settings"`
	PredictionsSettings               *PredictionsSettings               `tfsdk:"predictions_settings"`
	FeatureCacheSettings              *FeatureCacheSettings              `tfsdk:"feature_cache_settings"`
	RetrainingSettings                *RetrainingSettings                `tfsdk:"retraining_settings"`
}

type BasicDeploymentSetting struct {
	Enabled types.Bool `tfsdk:"enabled"`
}

type PredictionsByForecastDateSettings struct {
	Enabled        types.Bool   `tfsdk:"enabled"`
	ColumnName     types.String `tfsdk:"column_name"`
	DatetimeFormat types.String `tfsdk:"datetime_format"`
}

type SegmentAnalysisSettings struct {
	Enabled    types.Bool     `tfsdk:"enabled"`
	Attributes []types.String `tfsdk:"attributes"`
}

type BiasAndFairnessSettings struct {
	ProtectedFeatures     []types.String `tfsdk:"protected_features"`
	PreferableTargetValue types.Bool     `tfsdk:"preferable_target_value"`
	FairnessMetricSet     types.String   `tfsdk:"fairness_metric_set"`
	FairnessThreshold     types.Float64  `tfsdk:"fairness_threshold"`
}

type DriftTrackingSettings struct {
	TargetDriftEnabled  types.Bool     `tfsdk:"target_drift_enabled"`
	FeatureDriftEnabled types.Bool     `tfsdk:"feature_drift_enabled"`
	FeatureSelection    types.String   `tfsdk:"feature_selection"`
	TrackedFeatures     []types.String `tfsdk:"tracked_features"`
}

type DeploymentSettings struct {
	AssociationID        *AssociationIDSettings `tfsdk:"association_id"`
	PredictionRowStorage types.Bool             `tfsdk:"prediction_row_storage"`
	ChallengerAnalysis   types.Bool             `tfsdk:"challenger_analysis"`
	PredictionsSettings  *PredictionsSettings   `tfsdk:"predictions_settings"`
}

type AssociationIDSettings struct {
	AutoGenerateID               types.Bool     `tfsdk:"auto_generate_id"`
	ColumnNames                  []types.String `tfsdk:"column_names"`
	RequiredInPredictionRequests types.Bool     `tfsdk:"required_in_prediction_requests"`
}

type PredictionWarningSettings struct {
	Enabled          types.Bool        `tfsdk:"enabled"`
	CustomBoundaries *CustomBoundaries `tfsdk:"custom_boundaries"`
}

type CustomBoundaries struct {
	UpperBoundary types.Float64 `tfsdk:"uppder_boundary"`
	LowerBoundary types.Float64 `tfsdk:"lower_boundary"`
}

type PredictionIntervalsSettings struct {
	Enabled     types.Bool    `tfsdk:"enabled"`
	Percentiles []types.Int64 `tfsdk:"percentiles"`
}

type HealthSettings struct {
	Service               *ServiceHealthSettings       `tfsdk:"service"`
	DataDrift             *DataDriftHealthSettings     `tfsdk:"data_drift"`
	Accuracy              *AccuracyHealthSettings      `tfsdk:"accuracy"`
	Fairness              *FairnessHealthSettings      `tfsdk:"fairness"`
	CustomMetrics         *CustomMetricsHealthSettings `tfsdk:"custom_metrics"`
	PredictionsTimeliness *TimelinessHealthSettings    `tfsdk:"predictions_timeliness"`
	ActualsTimeliness     *TimelinessHealthSettings    `tfsdk:"actuals_timeliness"`
}

type ServiceHealthSettings struct {
	BatchCount types.Int64 `tfsdk:"batch_count"`
}

type DataDriftHealthSettings struct {
	BatchCount                 types.Int64    `tfsdk:"batch_count"`
	TimeInterval               types.String   `tfsdk:"time_interval"`
	DriftThreshold             types.Float64  `tfsdk:"drift_threshold"`
	ImportanceThreshold        types.Float64  `tfsdk:"importance_threshold"`
	LowImportanceWarningCount  types.Int64    `tfsdk:"low_importance_warning_count"`
	LowImportanceFailingCount  types.Int64    `tfsdk:"low_importance_failing_count"`
	HighImportanceWarningCount types.Int64    `tfsdk:"high_importance_warning_count"`
	HighImportanceFailingCount types.Int64    `tfsdk:"high_importance_failing_count"`
	ExcludeFeatures            []types.String `tfsdk:"exclude_features"`
	StarredFeatures            []types.String `tfsdk:"starred_features"`
}

type AccuracyHealthSettings struct {
	BatchCount       types.Int64   `tfsdk:"batch_count"`
	Metric           types.String  `tfsdk:"metric"`
	Measurement      types.String  `tfsdk:"measurement"`
	WarningThreshold types.Float64 `tfsdk:"warning_threshold"`
	FailingThreshold types.Float64 `tfsdk:"failing_threshold"`
}

type FairnessHealthSettings struct {
	ProtectedClassWarningCount types.Int64 `tfsdk:"protected_class_warning_count"`
	ProtectedClassFailingCount types.Int64 `tfsdk:"protected_class_failing_count"`
}

type CustomMetricsHealthSettings struct {
	WarningConditions []CustomMetricCondition `tfsdk:"warning_conditions"`
	FailingConditions []CustomMetricCondition `tfsdk:"failing_conditions"`
}

type CustomMetricCondition struct {
	MetricID        types.String  `tfsdk:"metric_id"`
	CompareOperator types.String  `tfsdk:"compare_operator"`
	Threshold       types.Float64 `tfsdk:"threshold"`
}

type TimelinessHealthSettings struct {
	Enabled           types.Bool   `tfsdk:"enabled"`
	ExpectedFrequency types.String `tfsdk:"expected_frequency"`
}

type PredictionsSettings struct {
	MinComputes      types.Int64  `tfsdk:"min_computes"`
	MaxComputes      types.Int64  `tfsdk:"max_computes"`
	ResourceBundleID types.String `tfsdk:"resource_bundle_id"`
}

type FeatureCacheSettings struct {
	Enabled  types.Bool `tfsdk:"enabled"`
	Fetching types.Bool `tfsdk:"fetching"`
	Schedule *Schedule  `tfsdk:"schedule"`
}

type RetrainingSettings struct {
	RetrainingUserID        types.String `tfsdk:"retraining_user_id"`
	DatasetID               types.String `tfsdk:"dataset_id"`
	CredentialID            types.String `tfsdk:"credential_id"`
	PredictionEnvironmentID types.String `tfsdk:"prediction_environment_id"`
}

// DeploymentRetrainingPolicyResourceModel describes the deployment retraining policy resource.
type DeploymentRetrainingPolicyResourceModel struct {
	ID                     types.String       `tfsdk:"id"`
	DeploymentID           types.String       `tfsdk:"deployment_id"`
	Name                   types.String       `tfsdk:"name"`
	Description            types.String       `tfsdk:"description"`
	Action                 types.String       `tfsdk:"action"`
	FeatureListStrategy    types.String       `tfsdk:"feature_list_strategy"`
	ModelSelectionStrategy types.String       `tfsdk:"model_selection_strategy"`
	AutopilotOptions       *AutopilotOptions  `tfsdk:"autopilot_options"`
	ProjectOptions         *ProjectOptions    `tfsdk:"project_options"`
	ProjectOptionsStrategy types.String       `tfsdk:"project_options_strategy"`
	TimeSeriesOptions      *TimeSeriesOptions `tfsdk:"time_series_options"`
	Trigger                *Trigger           `tfsdk:"trigger"`
	UseCaseID              types.String       `tfsdk:"use_case_id"`
}

type AutopilotOptions struct {
	BlendBestModels              types.Bool   `tfsdk:"blend_best_models"`
	Mode                         types.String `tfsdk:"mode"`
	RunLeakageRemovedFeatureList types.Bool   `tfsdk:"run_leakage_removed_feature_list"`
	ScoringCodeOnly              types.Bool   `tfsdk:"scoring_code_only"`
	ShapOnlyMode                 types.Bool   `tfsdk:"shap_only_mode"`
}

type ProjectOptions struct {
	CVMethod       types.String  `tfsdk:"cv_method"`
	HoldoutPct     types.Float64 `tfsdk:"holdout_pct"`
	ValidationPct  types.Float64 `tfsdk:"validation_pct"`
	Metric         types.String  `tfsdk:"metric"`
	Reps           types.Float64 `tfsdk:"reps"`
	ValidationType types.String  `tfsdk:"validation_type"`
}

type TimeSeriesOptions struct {
	CalendarID                       types.String  `tfsdk:"calendar_id"`
	DifferencingMethod               types.String  `tfsdk:"differencing_method"`
	ExponentiallyWeightedMovingAlpha types.Float64 `tfsdk:"exponentially_weighted_moving_alpha"`
	Periodicities                    []Periodicity `tfsdk:"periodicities"`
	TreatAsExponential               types.String  `tfsdk:"treat_as_exponential"`
}

type Periodicity struct {
	TimeSteps types.Int64  `tfsdk:"time_steps"`
	TimeUnit  types.String `tfsdk:"time_unit"`
}

type Trigger struct {
	CustomJobID             types.String `tfsdk:"custom_job_id"`
	MinIntervalBetweenRuns  types.String `tfsdk:"min_interval_between_runs"`
	Schedule                *Schedule    `tfsdk:"schedule"`
	StatusDeclinesToFailing types.Bool   `tfsdk:"status_declines_to_failing"`
	StatusDeclinesToWarning types.Bool   `tfsdk:"status_declines_to_warning"`
	StatusStillInDecline    types.Bool   `tfsdk:"status_still_in_decline"`
	Type                    types.String `tfsdk:"type"`
}

type NotificationPolicyResourceModel struct {
	ID                types.String `tfsdk:"id"`
	Name              types.String `tfsdk:"name"`
	ChannelID         types.String `tfsdk:"channel_id"`
	ChannelScope      types.String `tfsdk:"channel_scope"`
	RelatedEntityID   types.String `tfsdk:"related_entity_id"`
	RelatedEntityType types.String `tfsdk:"related_entity_type"`
	Active            types.Bool   `tfsdk:"active"`
	EventGroup        types.String `tfsdk:"event_group"`
	EventType         types.String `tfsdk:"event_type"`
	MaximalFrequency  types.String `tfsdk:"maximal_frequency"`
}

type NotificationChannelResourceModel struct {
	ID                types.String   `tfsdk:"id"`
	Name              types.String   `tfsdk:"name"`
	ChannelType       types.String   `tfsdk:"channel_type"`
	ContentType       types.String   `tfsdk:"content_type"`
	CustomHeaders     []CustomHeader `tfsdk:"custom_headers"`
	DREntities        []DREntity     `tfsdk:"dr_entities"`
	EmailAddress      types.String   `tfsdk:"email_address"`
	LanguageCode      types.String   `tfsdk:"language_code"`
	PayloadUrl        types.String   `tfsdk:"payload_url"`
	RelatedEntityID   types.String   `tfsdk:"related_entity_id"`
	RelatedEntityType types.String   `tfsdk:"related_entity_type"`
	SecretToken       types.String   `tfsdk:"secret_token"`
	ValidateSsl       types.Bool     `tfsdk:"validate_ssl"`
	VerificationCode  types.String   `tfsdk:"verification_code"`
}

type CustomHeader struct {
	Name  types.String `tfsdk:"name"`
	Value types.String `tfsdk:"value"`
}

type DREntity struct {
	ID   types.String `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

// QAApplicationResourceModel describes the Q&A application resource.

type QAApplicationResourceModel struct {
	ID                       types.String `tfsdk:"id"`
	SourceID                 types.String `tfsdk:"source_id"`
	SourceVersionID          types.String `tfsdk:"source_version_id"`
	Name                     types.String `tfsdk:"name"`
	DeploymentID             types.String `tfsdk:"deployment_id"`
	ApplicationUrl           types.String `tfsdk:"application_url"`
	ExternalAccessEnabled    types.Bool   `tfsdk:"external_access_enabled"`
	ExternalAccessRecipients types.List   `tfsdk:"external_access_recipients"`
	AllowAutoStopping        types.Bool   `tfsdk:"allow_auto_stopping"`
}

type ApplicationSourceResourceModel struct {
	ID                       types.String          `tfsdk:"id"`
	VersionID                types.String          `tfsdk:"version_id"`
	Name                     types.String          `tfsdk:"name"`
	BaseEnvironmentID        types.String          `tfsdk:"base_environment_id"`
	BaseEnvironmentVersionID types.String          `tfsdk:"base_environment_version_id"`
	FolderPath               types.String          `tfsdk:"folder_path"`
	FolderPathHash           types.String          `tfsdk:"folder_path_hash"`
	Files                    types.Dynamic         `tfsdk:"files"`
	FilesHashes              types.List            `tfsdk:"files_hashes"`
	Resources                basetypes.ObjectValue `tfsdk:"resources"`
	RuntimeParameterValues   types.List            `tfsdk:"runtime_parameter_values"`
	RequiredKeyScopeLevel    types.String          `tfsdk:"required_key_scope_level"`
}

type ApplicationSourceFromTemplateResourceModel struct {
	ID                       types.String          `tfsdk:"id"`
	VersionID                types.String          `tfsdk:"version_id"`
	TemplateID               types.String          `tfsdk:"template_id"`
	Name                     types.String          `tfsdk:"name"`
	BaseEnvironmentID        types.String          `tfsdk:"base_environment_id"`
	BaseEnvironmentVersionID types.String          `tfsdk:"base_environment_version_id"`
	FolderPath               types.String          `tfsdk:"folder_path"`
	FolderPathHash           types.String          `tfsdk:"folder_path_hash"`
	Files                    types.Dynamic         `tfsdk:"files"`
	FilesHashes              types.List            `tfsdk:"files_hashes"`
	Resources                basetypes.ObjectValue `tfsdk:"resources"`
	RuntimeParameterValues   types.List            `tfsdk:"runtime_parameter_values"`
}

type CustomApplicationResourceModel struct {
	ID                       types.String          `tfsdk:"id"`
	SourceID                 types.String          `tfsdk:"source_id"`
	SourceVersionID          types.String          `tfsdk:"source_version_id"`
	Name                     types.String          `tfsdk:"name"`
	ApplicationUrl           types.String          `tfsdk:"application_url"`
	ExternalAccessEnabled    types.Bool            `tfsdk:"external_access_enabled"`
	ExternalAccessRecipients types.List            `tfsdk:"external_access_recipients"`
	AllowAutoStopping        types.Bool            `tfsdk:"allow_auto_stopping"`
	Resources                basetypes.ObjectValue `tfsdk:"resources"`
	UseCaseIDs               []types.String        `tfsdk:"use_case_ids"`
	RequiredKeyScopeLevel    types.String          `tfsdk:"required_key_scope_level"`
}

type CustomApplicationFromEnvironmentResourceModel struct {
	ID                       types.String          `tfsdk:"id"`
	EnvironmentID            types.String          `tfsdk:"environment_id"`
	EnvironmentVersionID     types.String          `tfsdk:"environment_version_id"`
	Name                     types.String          `tfsdk:"name"`
	ApplicationUrl           types.String          `tfsdk:"application_url"`
	ExternalAccessEnabled    types.Bool            `tfsdk:"external_access_enabled"`
	ExternalAccessRecipients types.List            `tfsdk:"external_access_recipients"`
	AllowAutoStopping        types.Bool            `tfsdk:"allow_auto_stopping"`
	Resources                basetypes.ObjectValue `tfsdk:"resources"`
	UseCaseIDs               []types.String        `tfsdk:"use_case_ids"`
	RequiredKeyScopeLevel    types.String          `tfsdk:"required_key_scope_level"`
}

// CredentialResourceModel describes the credential resource.
type ApiTokenCredentialResourceModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	ApiToken    types.String `tfsdk:"api_token"`
}

type BasicCredentialResourceModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	User        types.String `tfsdk:"user"`
	Password    types.String `tfsdk:"password"`
}

type GoogleCloudCredentialResourceModel struct {
	ID             types.String `tfsdk:"id"`
	Name           types.String `tfsdk:"name"`
	GCPKey         types.String `tfsdk:"gcp_key"`
	GCPKeyFile     types.String `tfsdk:"gcp_key_file"`
	GCPKeyFileHash types.String `tfsdk:"gcp_key_file_hash"`
}

type AwsCredentialResourceModel struct {
	ID                 types.String `tfsdk:"id"`
	Name               types.String `tfsdk:"name"`
	Description        types.String `tfsdk:"description"`
	AWSAccessKeyID     types.String `tfsdk:"aws_access_key_id"`
	AWSSecretAccessKey types.String `tfsdk:"aws_secret_access_key"`
	AWSSessionToken    types.String `tfsdk:"aws_session_token"`
	ConfigID           types.String `tfsdk:"config_id"`
}

type AzureCredentialResourceModel struct {
	ID                    types.String `tfsdk:"id"`
	Name                  types.String `tfsdk:"name"`
	Description           types.String `tfsdk:"description"`
	AzureConnectionString types.String `tfsdk:"azure_connection_string"`
}

// ExecutionEnvironmentDataSourceModel describes the execution environment data source resource.
type ExecutionEnvironmentDataSourceModel struct {
	Name                types.String `tfsdk:"name"`
	ID                  types.String `tfsdk:"id"`
	Description         types.String `tfsdk:"description"`
	ProgrammingLanguage types.String `tfsdk:"programming_language"`
	VersionID           types.String `tfsdk:"version_id"`
}

// ExecutionEnvironmentResourceModel describes the execution environment resource.
type ExecutionEnvironmentResourceModel struct {
	ID                  types.String   `tfsdk:"id"`
	Name                types.String   `tfsdk:"name"`
	ProgrammingLanguage types.String   `tfsdk:"programming_language"`
	Description         types.String   `tfsdk:"description"`
	UseCases            []types.String `tfsdk:"use_cases"`
	VersionID           types.String   `tfsdk:"version_id"`
	VersionDescription  types.String   `tfsdk:"version_description"`
	DockerContextPath   types.String   `tfsdk:"docker_context_path"`
	DockerContextHash   types.String   `tfsdk:"docker_context_hash"`
	DockerImage         types.String   `tfsdk:"docker_image"`
	DockerImageHash     types.String   `tfsdk:"docker_image_hash"`
	DockerImageUri      types.String   `tfsdk:"docker_image_uri"`
	BuildStatus         types.String   `tfsdk:"build_status"`
}

// BatchPredictionJobModel describes the batch prediction job resource.
type BatchPredictionJobDefinitionResourceModel struct {
	ID                          types.String        `tfsdk:"id"`
	DeploymentID                types.String        `tfsdk:"deployment_id"`
	Name                        types.String        `tfsdk:"name"`
	Enabled                     types.Bool          `tfsdk:"enabled"`
	Schedule                    *Schedule           `tfsdk:"schedule"`
	AbortOnError                types.Bool          `tfsdk:"abort_on_error"`
	ChunkSize                   types.Dynamic       `tfsdk:"chunk_size"`
	ColumnNamesRemapping        types.Map           `tfsdk:"column_names_remapping"`
	CSVSettings                 *CSVSettings        `tfsdk:"csv_settings"`
	ExplanationAlgorithm        types.String        `tfsdk:"explanation_algorithm"`
	IncludePredictionStatus     types.Bool          `tfsdk:"include_prediction_status"`
	IncludeProbabilities        types.Bool          `tfsdk:"include_probabilities"`
	IncludeProbabilitiesClasses []types.String      `tfsdk:"include_probabilities_classes"`
	IntakeSettings              IntakeSettings      `tfsdk:"intake_settings"`
	MaxExplanations             types.Int64         `tfsdk:"max_explanations"`
	NumConcurrent               types.Int64         `tfsdk:"num_concurrent"`
	OutputSettings              *OutputSettings     `tfsdk:"output_settings"`
	PassthroughColumns          []types.String      `tfsdk:"passthrough_columns"`
	PassthroughColumnsSet       types.String        `tfsdk:"passthrough_columns_set"`
	PredictionInstance          *PredictionInstance `tfsdk:"prediction_instance"`
	PredictionThreshold         types.Float64       `tfsdk:"prediction_threshold"`
	PredictionWarningEnabled    types.Bool          `tfsdk:"prediction_warning_enabled"`
	SkipDriftTracking           types.Bool          `tfsdk:"skip_drift_tracking"`
	ThresholdHigh               types.Float64       `tfsdk:"threshold_high"`
	ThresholdLow                types.Float64       `tfsdk:"threshold_low"`
	TimeseriesSettings          *TimeseriesSettings `tfsdk:"timeseries_settings"`
}

type Schedule struct {
	Minute     []types.String `tfsdk:"minute"`
	Hour       []types.String `tfsdk:"hour"`
	Month      []types.String `tfsdk:"month"`
	DayOfMonth []types.String `tfsdk:"day_of_month"`
	DayOfWeek  []types.String `tfsdk:"day_of_week"`
}

type IntakeSettings struct {
	Type         types.String `tfsdk:"type"`
	DatasetID    types.String `tfsdk:"dataset_id"`
	File         types.String `tfsdk:"file"`
	URL          types.String `tfsdk:"url"`
	CredentialID types.String `tfsdk:"credential_id"`
	EndpointURL  types.String `tfsdk:"endpoint_url"`
	DataStoreID  types.String `tfsdk:"data_store_id"`
	Query        types.String `tfsdk:"query"`
	Table        types.String `tfsdk:"table"`
	Schema       types.String `tfsdk:"schema"`
	Catalog      types.String `tfsdk:"catalog"`
	FetchSize    types.Int64  `tfsdk:"fetch_size"`
}

type CSVSettings struct {
	Delimiter types.String `tfsdk:"delimiter"`
	Encoding  types.String `tfsdk:"encoding"`
	QuoteChar types.String `tfsdk:"quotechar"`
}

type OutputSettings struct {
	CredentialID           types.String   `tfsdk:"credential_id"`
	Type                   types.String   `tfsdk:"type"`
	URL                    types.String   `tfsdk:"url"`
	Path                   types.String   `tfsdk:"path"`
	EndpointURL            types.String   `tfsdk:"endpoint_url"`
	DataStoreID            types.String   `tfsdk:"data_store_id"`
	Table                  types.String   `tfsdk:"table"`
	Schema                 types.String   `tfsdk:"schema"`
	Catalog                types.String   `tfsdk:"catalog"`
	StatementType          types.String   `tfsdk:"statement_type"`
	UpdateColumns          []types.String `tfsdk:"update_columns"`
	WhereColumns           []types.String `tfsdk:"where_columns"`
	CreateTableIfNotExists types.Bool     `tfsdk:"create_table_if_not_exists"`
}

type PredictionInstance struct {
	ApiKey       types.String `tfsdk:"api_key"`
	DatarobotKey types.String `tfsdk:"datarobot_key"`
	HostName     types.String `tfsdk:"host_name"`
	SSLEnabled   types.Bool   `tfsdk:"ssl_enabled"`
}

type TimeseriesSettings struct {
	ForecastPoint                    types.String `tfsdk:"forecast_point"`
	RelaxKnownInAdvanceFeaturesCheck types.Bool   `tfsdk:"relax_known_in_advance_features_check"`
	Type                             types.String `tfsdk:"type"`
	PredictionsStartDate             types.String `tfsdk:"predictions_start_date"`
	PredictionsEndDate               types.String `tfsdk:"predictions_end_date"`
}

type RuntimeParameterValueRequestModel struct {
	FieldName types.String `tfsdk:"field_name"`
	Type      types.String `tfsdk:"type"`
	Value     types.String `tfsdk:"value"`
}

type RuntimeParameterValueRequestModelList []RuntimeParameterValueRequestModel

type CustomJobScheduleModel struct {
	ID                 types.String                         `tfsdk:"id"`
	CustomJobID        types.String                         `tfsdk:"custom_job_id"`
	Schedule           Schedule                             `tfsdk:"schedule"`
	ParameterOverrides *[]RuntimeParameterValueRequestModel `tfsdk:"parameter_overrides"`
	ScheduledJobID     types.String                         `tfsdk:"scheduled_job_id"`
}

type CustomjobScheduleListModel struct {
	Data []CustomJobScheduleModel `tfsdk:"data"`
}

type AppOAuthResourceModel struct {
	ID             types.String `tfsdk:"id"`
	Name           types.String `tfsdk:"name"`
	OrgID          types.String `tfsdk:"org_id"`
	Type           types.String `tfsdk:"type"`
	ClientID       types.String `tfsdk:"client_id"`
	ClientSecret   types.String `tfsdk:"client_secret"`
	SecureConfigID types.String `tfsdk:"secure_config_id"`
	Status         types.String `tfsdk:"status"`
	Scopes         types.Set    `tfsdk:"scopes"`
}

// UserMCPToolMetadataResourceModel describes the user MCP tool metadata resource.
type UserMCPToolMetadataResourceModel struct {
	ID                 types.String `tfsdk:"id"`
	Name               types.String `tfsdk:"name"`
	Type               types.String `tfsdk:"type"`
	CreatedAt          types.String `tfsdk:"created_at"`
	UserId             types.String `tfsdk:"user_id"`
	UserName           types.String `tfsdk:"user_name"`
	MCPServerVersionID types.String `tfsdk:"mcp_server_version_id"`
}

// UserMCPPromptMetadataResourceModel describes the user MCP prompt metadata resource.
type UserMCPPromptMetadataResourceModel struct {
	ID                 types.String `tfsdk:"id"`
	Name               types.String `tfsdk:"name"`
	Type               types.String `tfsdk:"type"`
	CreatedAt          types.String `tfsdk:"created_at"`
	UserId             types.String `tfsdk:"user_id"`
	UserName           types.String `tfsdk:"user_name"`
	MCPServerVersionID types.String `tfsdk:"mcp_server_version_id"`
}

// UserMCPResourceMetadataResourceModel describes the user MCP prompt metadata resource.
type UserMCPResourceMetadataResourceModel struct {
	ID                 types.String `tfsdk:"id"`
	Name               types.String `tfsdk:"name"`
	Type               types.String `tfsdk:"type"`
	Uri                types.String `tfsdk:"uri"`
	CreatedAt          types.String `tfsdk:"created_at"`
	UserId             types.String `tfsdk:"user_id"`
	UserName           types.String `tfsdk:"user_name"`
	MCPServerVersionID types.String `tfsdk:"mcp_server_version_id"`
}

// ArtifactResourceModel describes the Workload API artifact resource.
type ArtifactResourceModel struct {
	ID                          types.String         `tfsdk:"id"`
	ArtifactID                  types.String         `tfsdk:"artifact_id"`
	Name                        types.String         `tfsdk:"name"`
	Description                 types.String         `tfsdk:"description"`
	Type                        types.String         `tfsdk:"type"`
	Status                      types.String         `tfsdk:"status"`
	ArtifactRepositoryID        types.String         `tfsdk:"artifact_repository_id"`
	CreatedArtifactRepositoryID types.String         `tfsdk:"created_artifact_repository_id"`
	Source                      *ArtifactSourceModel `tfsdk:"source"`
	Spec                        *ArtifactSpecModel   `tfsdk:"spec"`
}

// ArtifactSourceModel describes a local source tree uploaded to Files API.
type ArtifactSourceModel struct {
	Dir            types.String `tfsdk:"dir"`
	DirHash        types.String `tfsdk:"dir_hash"`
	GenerateIgnore types.Bool   `tfsdk:"generate_ignore"`
	WaitForBuild   types.Bool   `tfsdk:"wait_for_build"`
}

type ArtifactSpecModel struct {
	ContainerGroups []ArtifactContainerGroupModel `tfsdk:"container_groups"`
	A2AEnabled      types.Bool                    `tfsdk:"a2a_enabled"`
}

type ArtifactContainerGroupModel struct {
	Containers []ArtifactContainerModel `tfsdk:"containers"`
}

type ArtifactContainerModel struct {
	Name             types.String                       `tfsdk:"name"`
	ImageURI         types.String                       `tfsdk:"image_uri"`
	Primary          types.Bool                         `tfsdk:"primary"`
	Description      types.String                       `tfsdk:"description"`
	Port             types.Int64                        `tfsdk:"port"`
	Entrypoint       []types.String                     `tfsdk:"entrypoint"`
	Routes           []ArtifactContainerRouteModel      `tfsdk:"routes"`
	EnvironmentVars  []ArtifactEnvironmentVariableModel `tfsdk:"environment_vars"`
	StartupProbe     *ArtifactProbeConfigModel          `tfsdk:"startup_probe"`
	ReadinessProbe   *ArtifactProbeConfigModel          `tfsdk:"readiness_probe"`
	LivenessProbe    *ArtifactProbeConfigModel          `tfsdk:"liveness_probe"`
	ImageBuildConfig *ArtifactImageBuildConfigModel     `tfsdk:"image_build_config"`
	Build            types.Object                       `tfsdk:"build"`
}

type ArtifactImageBuildConfigModel struct {
	CodeRef    types.Object             `tfsdk:"code_ref"`
	Dockerfile *ArtifactDockerfileModel `tfsdk:"dockerfile"`
}

type ArtifactCodeRefModel struct {
	CatalogID        types.String `tfsdk:"catalog_id"`
	CatalogVersionID types.String `tfsdk:"catalog_version_id"`
}

type ArtifactDockerfileModel struct {
	Source                        types.String   `tfsdk:"source"`
	Path                          types.String   `tfsdk:"path"`
	ExecutionEnvironmentID        types.String   `tfsdk:"execution_environment_id"`
	ExecutionEnvironmentVersionID types.String   `tfsdk:"execution_environment_version_id"`
	Entrypoint                    []types.String `tfsdk:"entrypoint"`
}

type ArtifactEnvironmentVariableModel struct {
	Source         types.String `tfsdk:"source"`
	Name           types.String `tfsdk:"name"`
	Value          types.String `tfsdk:"value"`
	DrCredentialID types.String `tfsdk:"dr_credential_id"`
	Key            types.String `tfsdk:"key"`
}

type ArtifactContainerRouteModel struct {
	Path types.String `tfsdk:"path"`
	Auth types.String `tfsdk:"auth"`
}

type ArtifactProbeConfigModel struct {
	Path                types.String `tfsdk:"path"`
	Port                types.Int64  `tfsdk:"port"`
	Scheme              types.String `tfsdk:"scheme"`
	Host                types.String `tfsdk:"host"`
	InitialDelaySeconds types.Int64  `tfsdk:"initial_delay_seconds"`
	PeriodSeconds       types.Int64  `tfsdk:"period_seconds"`
	TimeoutSeconds      types.Int64  `tfsdk:"timeout_seconds"`
	FailureThreshold    types.Int64  `tfsdk:"failure_threshold"`
	SuccessThreshold    types.Int64  `tfsdk:"success_threshold"`
}

// ArtifactDataSourceModel describes the read-only artifact data source.
type ArtifactDataSourceModel struct {
	ArtifactID           types.String                 `tfsdk:"artifact_id"`
	Name                 types.String                 `tfsdk:"name"`
	Description          types.String                 `tfsdk:"description"`
	Type                 types.String                 `tfsdk:"type"`
	Status               types.String                 `tfsdk:"status"`
	Version              types.Int64                  `tfsdk:"version"`
	ArtifactRepositoryID types.String                 `tfsdk:"artifact_repository_id"`
	CreatedAt            types.String                 `tfsdk:"created_at"`
	UpdatedAt            types.String                 `tfsdk:"updated_at"`
	Creator              *ArtifactCreatorModel        `tfsdk:"creator"`
	Tags                 []ArtifactTagModel           `tfsdk:"tags"`
	Permissions          []types.String               `tfsdk:"permissions"`
	Spec                 *ArtifactSpecDataSourceModel `tfsdk:"spec"`
}

// ArtifactsDataSourceModel describes the plural artifact list data source.
type ArtifactsDataSourceModel struct {
	Status    types.String              `tfsdk:"status"`
	Limit     types.Int64               `tfsdk:"limit"`
	Artifacts []ArtifactDataSourceModel `tfsdk:"artifacts"`
}

type ArtifactCreatorModel struct {
	ID       types.String `tfsdk:"id"`
	FullName types.String `tfsdk:"full_name"`
	Email    types.String `tfsdk:"email"`
	Username types.String `tfsdk:"username"`
	Userhash types.String `tfsdk:"userhash"`
}

type ArtifactTagModel struct {
	ID    types.String `tfsdk:"id"`
	Name  types.String `tfsdk:"name"`
	Value types.String `tfsdk:"value"`
}

type ArtifactSpecDataSourceModel struct {
	ContainerGroups []ArtifactContainerGroupDSModel `tfsdk:"container_groups"`
	Storage         *ArtifactNimStorageModel        `tfsdk:"storage"`
	TemplateID      types.String                    `tfsdk:"template_id"`
	A2AEnabled      types.Bool                      `tfsdk:"a2a_enabled"`
}

type ArtifactContainerGroupDSModel struct {
	Name       types.String               `tfsdk:"name"`
	Containers []ArtifactContainerDSModel `tfsdk:"containers"`
}

type ArtifactContainerDSModel struct {
	Name             types.String                       `tfsdk:"name"`
	ImageURI         types.String                       `tfsdk:"image_uri"`
	Primary          types.Bool                         `tfsdk:"primary"`
	Description      types.String                       `tfsdk:"description"`
	Port             types.Int64                        `tfsdk:"port"`
	Entrypoint       []types.String                     `tfsdk:"entrypoint"`
	Routes           []ArtifactContainerRouteModel      `tfsdk:"routes"`
	EnvironmentVars  []ArtifactEnvironmentVariableModel `tfsdk:"environment_vars"`
	StartupProbe     *ArtifactProbeConfigModel          `tfsdk:"startup_probe"`
	ReadinessProbe   *ArtifactProbeConfigModel          `tfsdk:"readiness_probe"`
	LivenessProbe    *ArtifactProbeConfigModel          `tfsdk:"liveness_probe"`
	ImageBuildConfig *ArtifactImageBuildConfigDSModel   `tfsdk:"image_build_config"`
	Build            *ArtifactContainerBuildModel       `tfsdk:"build"`
	SecurityContext  *ArtifactSecurityContextModel      `tfsdk:"security_context"`
}

type ArtifactNimStorageModel struct {
	Mode    types.String `tfsdk:"mode"`
	PvcSize types.String `tfsdk:"pvc_size"`
}

type ArtifactImageBuildConfigDSModel struct {
	CodeRef    *ArtifactCodeRefDSModel  `tfsdk:"code_ref"`
	Dockerfile *ArtifactDockerfileModel `tfsdk:"dockerfile"`
}

type ArtifactCodeRefDSModel struct {
	Provider  types.String               `tfsdk:"provider"`
	Type      types.String               `tfsdk:"type"`
	DataRobot ArtifactDataRobotCodeModel `tfsdk:"datarobot"`
}

type ArtifactDataRobotCodeModel struct {
	CatalogID        types.String `tfsdk:"catalog_id"`
	CatalogVersionID types.String `tfsdk:"catalog_version_id"`
}

type ArtifactContainerBuildModel struct {
	ArtifactImageBuildID types.String `tfsdk:"artifact_image_build_id"`
	Status               types.String `tfsdk:"status"`
	CreatedAt            types.String `tfsdk:"created_at"`
}

type ArtifactSecurityContextModel struct {
	AllowPrivilegeEscalation types.Bool                   `tfsdk:"allow_privilege_escalation"`
	ReadOnlyRootFilesystem   types.Bool                   `tfsdk:"read_only_root_filesystem"`
	Capabilities             *ArtifactCapabilitiesModel   `tfsdk:"capabilities"`
	SeccompProfile           *ArtifactSeccompProfileModel `tfsdk:"seccomp_profile"`
}

type ArtifactCapabilitiesModel struct {
	Add  []types.String `tfsdk:"add"`
	Drop []types.String `tfsdk:"drop"`
}

type ArtifactSeccompProfileModel struct {
	Type             types.String `tfsdk:"type"`
	LocalhostProfile types.String `tfsdk:"localhost_profile"`
}

// WorkloadResourceModel describes the Workload API workload resource.
type WorkloadResourceModel struct {
	ID          types.String         `tfsdk:"id"`
	Name        types.String         `tfsdk:"name"`
	Description types.String         `tfsdk:"description"`
	Importance  types.String         `tfsdk:"importance"`
	Type        types.String         `tfsdk:"type"`
	ArtifactID  types.String         `tfsdk:"artifact_id"`
	Endpoint    types.String         `tfsdk:"endpoint"`
	Status      types.String         `tfsdk:"status"`
	Placements  types.List           `tfsdk:"placements"`
	UseCaseID   types.String         `tfsdk:"use_case_id"`
	Tags        types.Set            `tfsdk:"tags"`
	Runtime     WorkloadRuntimeModel `tfsdk:"runtime"`
}

type WorkloadRuntimeModel struct {
	ContainerGroups        []WorkloadGroupRuntimeModel     `tfsdk:"container_groups"`
	EnclaveSelectionPolicy types.String                    `tfsdk:"enclave_selection_policy"`
	Enclaves               types.List                      `tfsdk:"enclaves"`
	ReplacementPolicy      *WorkloadReplacementPolicyModel `tfsdk:"replacement_policy"`
}

type WorkloadReplacementPolicyModel struct {
	WarmupMinutes         types.Int64 `tfsdk:"warmup_minutes"`
	KeepOldVersionMinutes types.Int64 `tfsdk:"keep_old_version_minutes"`
}

type WorkloadGroupRuntimeModel struct {
	Name                  types.String                     `tfsdk:"name"`
	ReplicaCount          types.Int64                      `tfsdk:"replica_count"`
	Autoscaling           *WorkloadAutoscalingModel        `tfsdk:"autoscaling"`
	ResourceBundles       []types.String                   `tfsdk:"resource_bundles"`
	BundleSelectionPolicy types.String                     `tfsdk:"bundle_selection_policy"`
	Containers            []WorkloadContainerOverrideModel `tfsdk:"containers"`
}

type WorkloadContainerOverrideModel struct {
	Name               types.String                     `tfsdk:"name"`
	ResourceAllocation *WorkloadResourceAllocationModel `tfsdk:"resource_allocation"`
}

type WorkloadResourceAllocationModel struct {
	CPU       types.Float64 `tfsdk:"cpu"`
	GPU       types.Float64 `tfsdk:"gpu"`
	GPUMemory types.String  `tfsdk:"gpu_memory"`
	Memory    types.String  `tfsdk:"memory"`
}

type WorkloadAutoscalingModel struct {
	Enabled         types.Bool                       `tfsdk:"enabled"`
	MinReplicaCount types.Int64                      `tfsdk:"min_replica_count"`
	MaxReplicaCount types.Int64                      `tfsdk:"max_replica_count"`
	Policies        []WorkloadAutoscalingPolicyModel `tfsdk:"policies"`
}

type WorkloadAutoscalingPolicyModel struct {
	ScalingMetric types.String  `tfsdk:"scaling_metric"`
	Target        types.Float64 `tfsdk:"target"`
}

// QuotaResourceModel describes the datarobot_quota resource. default_rules is a set
// (the order DataRobot echoes back is not significant), so reordering does not show
// as a diff.
type QuotaResourceModel struct {
	ID           types.String     `tfsdk:"id"`
	ResourceType types.String     `tfsdk:"resource_type"`
	ResourceID   types.String     `tfsdk:"resource_id"`
	DefaultRules []QuotaRuleModel `tfsdk:"default_rules"`
}

type QuotaRuleModel struct {
	Rule   types.String `tfsdk:"rule"`
	Limit  types.Int64  `tfsdk:"limit"`
	Window types.String `tfsdk:"window"`
}

// GroupDataSourceModel describes the directory group data source.
type GroupDataSourceModel struct {
	Name               types.String `tfsdk:"name"`
	ID                 types.String `tfsdk:"id"`
	Description        types.String `tfsdk:"description"`
	ProvisioningSource types.String `tfsdk:"provisioning_source"`
}

// DeploymentSharedRoleResourceModel describes a group's role on a deployment.
type DeploymentSharedRoleResourceModel struct {
	ID           types.String `tfsdk:"id"`
	DeploymentID types.String `tfsdk:"deployment_id"`
	GroupName    types.String `tfsdk:"group_name"`
	GroupID      types.String `tfsdk:"group_id"`
	Role         types.String `tfsdk:"role"`
}
