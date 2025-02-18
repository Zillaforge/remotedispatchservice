package constants

const (
	Name           = "RemoteDispatchService"
	PascalCaseName = "RemoteDispatchService"
	SnakeCaseName  = "remote_dispatch_service"
	KebabCaseName  = "remote-dispatch-service"
	UpperAbbrName  = "RDS"
	LowerAbbrName  = "rds"

	Kind                 = PascalCaseName
	Version              = "1.0.6"
	APIPrefix            = "/" + LowerAbbrName + "/api/"
	APIVersion           = "v1"
	GlobalConfigPath     = "etc/ASUS"
	GlobalConfigFilename = KebabCaseName + ".yaml"
	ProductUUIDFilePath  = "/sys/class/dmi/id/product_uuid"

	//Workflow log
	RequestID          = "Request-ID"
	Middleware         = "Middleware"
	Authentication     = "Authentication"
	Storage            = "Storage"
	Controller         = "Controller"
	Server             = "Server"
	Module             = "Module"
	Cmd                = "Cmd"
	Plugin             = "Plugin"
	GRPC               = "GRPC"
	FSM                = "FSM"
	MessageID          = "Message-ID"
	ControllerMigrator = "Controller.Migrator"
	MiddlewareMigrator = "Middleware.Migrator"
	Task               = "Task"
	Executor           = "Executor"

	// Query Keys ...
	QueryToken     = "token"
	QueryNamespace = "namespace"

	// Header Keys ...
	HdrHostID                = "Host-ID"
	HdrLocationID            = "Location-ID"
	HdrVersionID             = "Version-ID"
	HdrAuthorization         = "Authorization"
	HdrNamespace             = "X-Namespace"
	HdrProjectIDFromKong     = "Project-ID"
	HdrUserIDFromKong        = "User-ID"
	HdrUserRoleFromKong      = "User-Role"
	HdrProjectActiveFromKong = "Project-Active"
	HdrSystemAdminFromKong   = "System-Admin"
	HdrUserAccountFromKong   = "User-Account"
	HdrSAATUserIDFromKong    = "SAAT-User-ID"

	// Context
	CtxLocationID    = HdrLocationID
	CtxHostID        = HdrHostID
	CtxUserID        = "ctxUserID"
	CtxUserAccount   = "ctxUserAccount"
	CtxProjectID     = "ctxProjectID"
	CtxTenantRole    = "ctxTenantRole"
	CtxOperationName = "ctxOperationName"
	CtxCreator       = "ctxCreator"
	CtxNamespace     = "ctxNamespace"
	CtxIsSystemAdmin = "ctxIsSystemAdmin"
	CtxJobLogInfo    = "ctxJobLogInfo"
	CtxSAATUserID    = "ctxSAATUserID"

	// Params
	ParamProjectID  = "project-id"
	ParamModelID    = "model-id"
	ParamReleaseID  = "release-id"
	ParamShareID    = "share-id"
	ParamSecretID   = "secret-id"
	ParamResourceID = "resource-id"
	ParamFlavorID   = "flavor-id"
	ParamSkeletonID = "skeleton-id"
	ParamTaskID     = "task-id"
	ParamJobID      = "job-id"

	//ReconcileKey ...
	ReconcileKey = "eventpublish"
	SyncKey      = "syncevent"
	AsyncKey     = "asyncevent"

	// RDS Paths
	DESPath = "{{.ProjectID}}/data/{{.ResourceID}}.data"
	DRSPath = "{{.ProjectID}}/jobs/{{.ResourceID}}.job"
	CRMPath = "{{.ProjectID}}/images/{{.ResourceID}}.image"

	//Resource Type
	ResourceTypeImage   = "image"
	ResourceTypeDataset = "dataset"

	// Skeleton Type
	SkeletonTypeSingularity = "singularity"
	SkeletonTypeNextflow    = "nextflow"

	// Message Queue
	QueueExchange = "rds"

	// Kubernetes Configuration
	ContainerName   = "rclone-apps"
	VolumeMountName = "rclone-config-volume"
	VolumeMountPath = "/root/.config/rclone/rclone.conf"
	SubPath         = "rclone.conf"
	PodResourceName = "pods"
	DataVolume      = "data-volume"
	SSLMountPath    = "/data"

	// JobResource
	JobResourceStatusPending = "pending"
	JobResourceTypeLog       = "log"
	JobResourceTypeResult    = "result"

	// Resource Progress Type
	PullImageResourceProgressType = "pull-image"
	MigrateResourceProgressType   = "migrate"

	// Database Where Keys
	DBWhereProjectID = "project-id"
	DBWhereNamespace = "namespace"
	DBWhereTaskID    = "task-id"
	DBWhereJobID     = "job-id"
	DBWhereUserID    = "user-id"
	DBWhereIsDeleted = "is-deleted"
	DBWhereExpiredAt = "expired-at"
)

type CtxWithExtraVal struct{}

var (
	ResourceTypes    = []string{ResourceTypeImage, ResourceTypeDataset}
	SkeletonTypes    = []string{SkeletonTypeSingularity, SkeletonTypeNextflow}
	JobResourceTypes = []string{JobResourceTypeLog, JobResourceTypeResult}
)
