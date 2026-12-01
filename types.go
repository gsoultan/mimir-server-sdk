// Copyright (c) 2026 Gembit Soultan Shirazi
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0 OR PolyForm-Small-Business-1.0.0 OR LicenseRef-Commercial
//
// This file is part of mimir-server-sdk, the Go client for mimir-server,
// created and owned by Gembit Soultan Shirazi.
// It is free to use for personal and other noncommercial purposes, for
// nonprofits, and for companies with fewer than 100 people and under
// 1,000,000 USD in yearly revenue, under the PolyForm Noncommercial and
// PolyForm Small Business licenses. Any other use needs a commercial
// license from Gembit Soultan Shirazi. See the LICENSE and LICENSING.md files
// at the root of this repository.

package mimirsdk

import mimirv1 "github.com/gsoultan/mimir-server/gen/mimir/v1"

// The server's types, under the names the server gives them. See the
// server's proto files (proto/mimir/v1) for what each field means.
type (
	Role                       = mimirv1.Role
	Access                     = mimirv1.Access
	User                       = mimirv1.User
	Session                    = mimirv1.Session
	APIKey                     = mimirv1.ApiKey
	AuditEvent                 = mimirv1.AuditEvent
	Architecture               = mimirv1.Architecture
	Column                     = mimirv1.Column
	ModelStatus                = mimirv1.ModelStatus
	Model                      = mimirv1.Model
	LanguageSettings           = mimirv1.LanguageSettings
	Tensor                     = mimirv1.Tensor
	Guess                      = mimirv1.Guess
	ChatMessage                = mimirv1.ChatMessage
	Limits                     = mimirv1.Limits
	UsageRow                   = mimirv1.UsageRow
	Team                       = mimirv1.Team
	TemplateCategory           = mimirv1.TemplateCategory
	TemplateColumn             = mimirv1.TemplateColumn
	Template                   = mimirv1.Template
	DataCheck                  = mimirv1.DataCheck
	DatasetKind                = mimirv1.DatasetKind
	Dataset                    = mimirv1.Dataset
	StorageSource              = mimirv1.StorageSource
	Row                        = mimirv1.Row
	Bucket                     = mimirv1.Bucket
	Connection                 = mimirv1.Connection
	JobStatus                  = mimirv1.JobStatus
	TrainingSettings           = mimirv1.TrainingSettings
	Layer                      = mimirv1.Layer
	EpochResult                = mimirv1.EpochResult
	Job                        = mimirv1.Job
	RunReport                  = mimirv1.RunReport
	ClassScore                 = mimirv1.ClassScore
	ConfusionRow               = mimirv1.ConfusionRow
	GuessPoint                 = mimirv1.GuessPoint
	Benchmark                  = mimirv1.Benchmark
	BenchmarkScore             = mimirv1.BenchmarkScore
	Candidate                  = mimirv1.Candidate
	Scoring                    = mimirv1.Scoring
	Collection                 = mimirv1.Collection
	Document                   = mimirv1.Document
	Passage                    = mimirv1.Passage
	Webhook                    = mimirv1.Webhook
	DeliveryStatus             = mimirv1.DeliveryStatus
	Delivery                   = mimirv1.Delivery
	Worker                     = mimirv1.Worker
	Stats                      = mimirv1.Stats
	ModelVersion               = mimirv1.ModelVersion
	ModelVersionSource         = mimirv1.ModelVersionSource
	QualityDay                 = mimirv1.QualityDay
	CreateModelRequest         = mimirv1.CreateModelRequest
	UpdateModelRequest         = mimirv1.UpdateModelRequest
	SaveArchitectureRequest    = mimirv1.SaveArchitectureRequest
	PredictRequest             = mimirv1.PredictRequest
	PredictResponse            = mimirv1.PredictResponse
	ExplainResponse            = mimirv1.ExplainResponse
	ExplainModelResponse       = mimirv1.ExplainModelResponse
	Contribution               = mimirv1.Contribution
	ColumnImportance           = mimirv1.ColumnImportance
	GenerateRequest            = mimirv1.GenerateRequest
	GenerateResponse           = mimirv1.GenerateResponse
	GenerateStreamRequest      = mimirv1.GenerateStreamRequest
	GenerateStreamResponse     = mimirv1.GenerateStreamResponse
	ChatRequest                = mimirv1.ChatRequest
	ChatResponse               = mimirv1.ChatResponse
	GetDeviceModelResponse     = mimirv1.GetDeviceModelResponse
	CompareJobsResponse        = mimirv1.CompareJobsResponse
	CreateBenchmarkRequest     = mimirv1.CreateBenchmarkRequest
	GetBenchmarkResponse       = mimirv1.GetBenchmarkResponse
	CreateScoringRequest       = mimirv1.CreateScoringRequest
	VisitStop                  = mimirv1.VisitStop
	Salesperson                = mimirv1.Salesperson
	PlanVisitsRequest          = mimirv1.PlanVisitsRequest
	PlanVisitsResponse         = mimirv1.PlanVisitsResponse
	Route                      = mimirv1.Route
	PlannedVisit               = mimirv1.PlannedVisit
	VisitPlanSettings          = mimirv1.VisitPlanSettings
	VisitPlan                  = mimirv1.VisitPlan
	PlanSchedule               = mimirv1.PlanSchedule
	PlanSalesperson            = mimirv1.PlanSalesperson
	PlannedCustomer            = mimirv1.PlannedCustomer
	DayVisit                   = mimirv1.DayVisit
	PlanDay                    = mimirv1.PlanDay
	SalespersonPlan            = mimirv1.SalespersonPlan
	CreateVisitPlanRequest     = mimirv1.CreateVisitPlanRequest
	SimulateVisitPlanResponse  = mimirv1.SimulateVisitPlanResponse
	GetSalespersonPlanResponse = mimirv1.GetSalespersonPlanResponse
	GetScoringResponse         = mimirv1.GetScoringResponse
	CreateCollectionRequest    = mimirv1.CreateCollectionRequest
	UpdateCollectionRequest    = mimirv1.UpdateCollectionRequest
	GetCollectionResponse      = mimirv1.GetCollectionResponse
	AskRequest                 = mimirv1.AskRequest
	AskResponse                = mimirv1.AskResponse
	GetModelQualityResponse    = mimirv1.GetModelQualityResponse
	CreateDatasetRequest       = mimirv1.CreateDatasetRequest
	CreateDatasetResponse      = mimirv1.CreateDatasetResponse
	GetDatasetResponse         = mimirv1.GetDatasetResponse
	CheckDatasetRequest        = mimirv1.CheckDatasetRequest
	CheckDatasetResponse       = mimirv1.CheckDatasetResponse
	TestQueryResponse          = mimirv1.TestQueryResponse
	TestBucketRequest          = mimirv1.TestBucketRequest
	TestBucketResponse         = mimirv1.TestBucketResponse
	CreateJobRequest           = mimirv1.CreateJobRequest
	SignInResponse             = mimirv1.SignInResponse
	VerifySecondFactorResponse = mimirv1.VerifySecondFactorResponse
	WhoAmIResponse             = mimirv1.WhoAmIResponse
	GetSetupStateResponse      = mimirv1.GetSetupStateResponse
	CreateUserRequest          = mimirv1.CreateUserRequest
	UpdateUserRequest          = mimirv1.UpdateUserRequest
	CreateAPIKeyRequest        = mimirv1.CreateApiKeyRequest
	CreateAPIKeyResponse       = mimirv1.CreateApiKeyResponse
	CreateWebhookRequest       = mimirv1.CreateWebhookRequest
	CreateWebhookResponse      = mimirv1.CreateWebhookResponse
	UpdateWebhookRequest       = mimirv1.UpdateWebhookRequest
	GetWorkerResponse          = mimirv1.GetWorkerResponse
	CreateWorkerResponse       = mimirv1.CreateWorkerResponse
	GetUsageResponse           = mimirv1.GetUsageResponse
	GetSettingsResponse        = mimirv1.GetSettingsResponse
	Training                   = mimirv1.Training
	UpdateTrainingRequest      = mimirv1.UpdateTrainingRequest
	CheckDatabaseResponse      = mimirv1.CheckDatabaseResponse
	SetupRequest               = mimirv1.SetupRequest
	SetupResponse              = mimirv1.SetupResponse
	StartTwoFactorResponse     = mimirv1.StartTwoFactorResponse
	SignInKind                 = mimirv1.SignInKind
	SignInOption               = mimirv1.SignInOption
	SignInProvider             = mimirv1.SignInProvider
	SignInRule                 = mimirv1.SignInRule
	EmailAlerts                = mimirv1.EmailAlerts
	TelegramAlerts             = mimirv1.TelegramAlerts
	UpdateAlertsResponse       = mimirv1.UpdateAlertsResponse
	Retention                  = mimirv1.Retention
	Security                   = mimirv1.Security
	TwoFactorPolicy            = mimirv1.TwoFactorPolicy
	GetDatabaseInfoResponse    = mimirv1.GetDatabaseInfoResponse
	CloudGpu                   = mimirv1.CloudGpu
	CloudGpuProvider           = mimirv1.CloudGpuProvider
	CloudGpuChoice             = mimirv1.CloudGpuChoice
	GetCloudGpuResponse        = mimirv1.GetCloudGpuResponse
	UpdateCloudGpuRequest      = mimirv1.UpdateCloudGpuRequest
)

// Role values.
const (
	RoleViewer = mimirv1.Role_ROLE_VIEWER
	RoleEditor = mimirv1.Role_ROLE_EDITOR
	RoleAdmin  = mimirv1.Role_ROLE_ADMIN
	RoleOwner  = mimirv1.Role_ROLE_OWNER
)

// ModelStatus values.
const (
	ModelStatusReady  = mimirv1.ModelStatus_MODEL_STATUS_READY
	ModelStatusFailed = mimirv1.ModelStatus_MODEL_STATUS_FAILED
)

// ModelVersionSource values: where a version's weights came from.
const (
	ModelVersionSourceUploaded     = mimirv1.ModelVersionSource_MODEL_VERSION_SOURCE_UPLOADED
	ModelVersionSourceTrained      = mimirv1.ModelVersionSource_MODEL_VERSION_SOURCE_TRAINED
	ModelVersionSourceKeepLearning = mimirv1.ModelVersionSource_MODEL_VERSION_SOURCE_KEEP_LEARNING
)

// JobStatus values.
const (
	JobStatusQueued    = mimirv1.JobStatus_JOB_STATUS_QUEUED
	JobStatusRunning   = mimirv1.JobStatus_JOB_STATUS_RUNNING
	JobStatusSucceeded = mimirv1.JobStatus_JOB_STATUS_SUCCEEDED
	JobStatusFailed    = mimirv1.JobStatus_JOB_STATUS_FAILED
	JobStatusCancelled = mimirv1.JobStatus_JOB_STATUS_CANCELLED
)

// DatasetKind values.
const (
	DatasetKindTable      = mimirv1.DatasetKind_DATASET_KIND_TABLE
	DatasetKindMnist      = mimirv1.DatasetKind_DATASET_KIND_MNIST
	DatasetKindPhotos     = mimirv1.DatasetKind_DATASET_KIND_PHOTOS
	DatasetKindPhotoTable = mimirv1.DatasetKind_DATASET_KIND_PHOTO_TABLE
	DatasetKindText       = mimirv1.DatasetKind_DATASET_KIND_TEXT
	DatasetKindSounds     = mimirv1.DatasetKind_DATASET_KIND_SOUNDS
	DatasetKindBoxes      = mimirv1.DatasetKind_DATASET_KIND_BOXES
)

// DeliveryStatus values.
const (
	DeliveryStatusPending   = mimirv1.DeliveryStatus_DELIVERY_STATUS_PENDING
	DeliveryStatusDelivered = mimirv1.DeliveryStatus_DELIVERY_STATUS_DELIVERED
	DeliveryStatusFailed    = mimirv1.DeliveryStatus_DELIVERY_STATUS_FAILED
)

// SignInKind values: the kinds of outside sign-in.
const (
	SignInKindGoogle = mimirv1.SignInKind_SIGN_IN_KIND_GOOGLE
	SignInKindGitHub = mimirv1.SignInKind_SIGN_IN_KIND_GITHUB
	SignInKindOIDC   = mimirv1.SignInKind_SIGN_IN_KIND_OIDC
)

// TwoFactorPolicy values: who must use two-step verification.
const (
	TwoFactorOptional = mimirv1.TwoFactorPolicy_TWO_FACTOR_POLICY_OPTIONAL
	TwoFactorAdmins   = mimirv1.TwoFactorPolicy_TWO_FACTOR_POLICY_ADMINS
	TwoFactorEveryone = mimirv1.TwoFactorPolicy_TWO_FACTOR_POLICY_EVERYONE
)
