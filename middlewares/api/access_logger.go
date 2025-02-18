package api

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/logger"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	pbac "pegasus-cloud.com/aes/toolkits/pbac/gin"
)

func AccessLoggerMiddleware(c *gin.Context) {
	// Start timer
	params := logger.NewAccessParams()
	start := time.Now()
	path := c.Request.URL.Path
	raw := c.Request.URL.RawQuery

	jobCreationParams := logger.NewJobCreationParams()

	// Process request
	c.Next()

	if raw != "" {
		path = path + "?" + raw
	}

	params.Meta.Latency = time.Since(start).String()
	params.Meta.Path = path
	params.Meta.Method = c.Request.Method
	params.Meta.StatusCode = c.Writer.Status()

	params.
		SetUserID(c.GetString("ctxUserID")).
		SetSAATUserIDByContext(c).
		SetProjectIDByContext(c).
		SetRequestID(c.GetString(cnt.RequestID)).
		SetTriggerType(logger.API).
		SetSourceIP(c.ClientIP()).
		SetAccessLoggerInfoByPBAC(c).Writer()

	// writing the job creation access log
	hasRouter, entity := pbac.Actions.Checker(c)
	if hasRouter {
		info := cnt.GetAccessLoggerInfo(entity.Action)
		// if the action is user:CreateJobByTask or admin:CreateJobByTask
		if info.Name == cnt.UserCreateJobByTask.Name || info.Name == cnt.AdminCreateJobByTask.Name {
			// if the response statusCode is 201
			if c.Writer.Status() == http.StatusCreated {
				getTaskDetailInput := &pb.GetTaskInput{ID: c.GetString(cnt.ParamTaskID)}
				getTaskDetailOutput, getTaskDetailErr := rds.GetTaskDetail(getTaskDetailInput, c)
				if getTaskDetailErr == nil {
					jobInfo, _ := c.Get(cnt.CtxJobLogInfo)
					jobCreationParams.SetTaskResourcesLogInfo(getTaskDetailOutput).SetJobLogInfo(jobInfo.(*pb.JobInfo)).Writer()
				}
			}
		}
	}
}
