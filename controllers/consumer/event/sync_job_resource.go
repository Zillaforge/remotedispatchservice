package event

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/modules/fsmhandler"
	jobResFSMMod "RemoteDispatchService/modules/fsmhandler/jobresource"
	jobResMod "RemoteDispatchService/modules/jobresource"
	"RemoteDispatchService/modules/msgqueue"
	"RemoteDispatchService/utility"
	"encoding/json"
	"fmt"
	"net/url"

	"go.uber.org/zap"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type SyncJobResourceInput struct {
	Body JobResourceBody `json:"body"`
	_    struct{}
}
type JobResourceBody struct {
	JobResourceID string `json:"jobResourceId"`
	JobID         string `json:"jobId"`
	_             struct{}
}

func SyncJobResource(c *msgqueue.Context) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)
	)

	ctx, f := tracer.StartWithContext(c, funcName)
	input := &SyncJobResourceInput{}
	defer f(
		tracer.Attributes{
			"input": &input,
			"error": &err,
		},
	)
	if unmarshalErr := json.Unmarshal(c.RawBody, input); unmarshalErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "json.Unmarshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("data", string(c.RawBody)),
		).Error(unmarshalErr.Error())
		return tkErr.New(cnt.EventSenderMalformedInputErr).WithInner(unmarshalErr)
	}

	zap.L().With(
		zap.String("job resource id", input.Body.JobResourceID),
	).Info("received message from msg queue service")

	// 呼叫 GetJobResource gRPC function 用 Job Resource ID 取得 Job ID
	getJobResourceInput := &pb.GetJobResourceInput{
		ID: input.Body.JobResourceID,
	}
	getJobResourceOutput, getJobResourceErr := rds.GetJobResource(getJobResourceInput, ctx)
	if getJobResourceErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "rds.GetJobResource(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getJobResourceInput),
		).Error(getJobResourceErr.Error())
		return tkErr.New(cnt.EventInternalServerErr)
	}

	// 呼叫 GetJob gRPC function 用 Job ID 取得 Job 資訊
	getJobInput := &pb.GetJobInput{
		ID: getJobResourceOutput.JobID,
	}
	getJobOutput, getJobErr := rds.GetJob(getJobInput, ctx)
	if getJobErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "rds.GetJob(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getJobInput),
		).Error(getJobErr.Error())
		return tkErr.New(cnt.EventInternalServerErr)
	}

	// 呼叫 GetTask gRPC function 用 Task ID 取得 Task 資訊
	getTaskInput := &pb.GetTaskInput{
		ID: getJobOutput.TaskID,
	}
	getTaskOutput, getTaskErr := rds.GetTask(getTaskInput, ctx)
	if getTaskErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "rds.GetTask(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getTaskInput),
		).Error(getTaskErr.Error())
		return tkErr.New(cnt.EventInternalServerErr)
	}

	u, parseErr := url.Parse(*getJobOutput.OutputURI)
	if parseErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "url.Parse(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("rawURL", *getJobOutput.OutputURI),
		).Error(parseErr.Error())
		return tkErr.New(cnt.EventInternalServerErr)
	}

	migrateInput := &jobResMod.MigrateInput{
		Name:          fmt.Sprintf("%s_to_%s", getTaskOutput.Provider, u.Scheme),
		Namespace:     getTaskOutput.Namespace,
		JobID:         getJobOutput.ID,
		JobResourceID: input.Body.JobResourceID,
		ProjectID:     getTaskOutput.ProjectID,
		URI:           *getJobOutput.OutputURI,
		Type:          getJobResourceOutput.Type,
	}

	if migrateErr := jobResMod.Migrate(ctx, migrateInput); migrateErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "jobResMod.Migrate(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", migrateInput),
		).Error(migrateErr.Error())
		// 切換 FSM 狀態 -> failed
		if eventErr := fsmhandler.JobResourceFSM.Event(c, migrateInput.JobResourceID, jobResFSMMod.ErrorEvent, fsmhandler.ErrMessage(migrateErr.Error())); eventErr != nil {
			zap.L().With(
				zap.String(cnt.GRPC, "fsmhandler.JobResourceFSM.Event(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.String("id", migrateInput.JobResourceID),
				zap.String("event", jobResFSMMod.ErrorEvent),
			).Error(eventErr.Error())
			return tkErr.New(cnt.EventInternalServerErr)
		}
		return tkErr.New(cnt.EventInternalServerErr)
	}
	return nil
}
