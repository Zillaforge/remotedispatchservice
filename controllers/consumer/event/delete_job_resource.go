package event

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/modules/jobresource"
	"RemoteDispatchService/modules/msgqueue"
	"RemoteDispatchService/utility"
	"encoding/json"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type DeleteJobResourceInput struct {
	Body   JobResourceBody `json:"body"`
	TaskID string          `json:"-"`
	JobID  string          `json:"-"`
	_      struct{}
}

func DeleteJobResource(c *msgqueue.Context) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)
	)
	ctx, f := tracer.StartWithContext(c, funcName)
	input := &DeleteJobResourceInput{}
	defer f(
		tracer.Attributes{
			"input": &input,
			"error": &err,
		},
	)

	// 從 MSG Queue 的 Message 中取得 Body 內容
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
	).Info("received DeleteJobResource message from msg queue service")

	// 透過 JobResourceID 取得 JobResource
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

	// 透過 JobID 取得 Job
	getJobInput := &pb.GetJobInput{
		ID: input.JobID,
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

	// 透過 TaskID 取得 Provider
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

	// 刪除 Provider 端的 JobResource
	deleteInput := &jobresource.DeleteInput{
		JobID:         input.JobID,
		JobResourceID: input.Body.JobResourceID,
		ProjectID:     getTaskOutput.ProjectID,
		Provider:      getJobResourceOutput.Provider,
		Type:          getJobResourceOutput.Type,
	}
	if deleteErr := jobresource.Delete(ctx, deleteInput); deleteErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "jobresource.Delete(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", deleteInput),
		).Error(deleteErr.Error())
		// 切換 FSM 狀態 -> failed
		return tkErr.New(cnt.EventInternalServerErr)
	}
	return nil
}
