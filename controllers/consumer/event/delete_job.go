package event

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/modules/job"
	"RemoteDispatchService/modules/msgqueue"
	"RemoteDispatchService/utility"
	"encoding/json"

	"go.uber.org/zap"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type JobBody struct {
	JobID     string `json:"jobId"`
	ProjectID string `json:"projectId"`
	Provider  string `json:"provider"`
	_         struct{}
}

type DeleteJobInput struct {
	Body   JobBody `json:"body"`
	TaskID string  `json:"-"`
	_      struct{}
}

func DeleteJob(c *msgqueue.Context) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)
	)
	ctx, f := tracer.StartWithContext(c, funcName)
	input := &DeleteJobInput{}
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
		zap.String("job id", input.Body.JobID),
	).Info("received DeleteJob message from msg queue service")

	// 刪除 Provider 端的 Job
	deleteInput := &job.DeleteInput{
		JobID:     input.Body.JobID,
		ProjectID: input.Body.ProjectID,
		Provider:  input.Body.Provider,
	}
	if deleteErr := job.Delete(ctx, deleteInput); deleteErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "job.Delete(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", deleteInput),
		).Error(deleteErr.Error())
		// 切換 FSM 狀態 -> failed
		return tkErr.New(cnt.EventInternalServerErr)
	}
	return nil
}
