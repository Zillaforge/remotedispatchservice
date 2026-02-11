package system

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/api"
	util "RemoteDispatchService/utility"
	"fmt"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type DownloadLogInput struct {
	Filename   string `form:"filename" binding:"required"`
	From       string `form:"from" binding:"required"`
	Attachment bool   `form:"attachment"`
}

func DownloadLog(c *gin.Context) {
	var (
		err        error
		statusCode = http.StatusOK
		input      = &DownloadLogInput{}
		requestID  = util.MustGetContextRequestID(c)
		funcName   = tkUtils.NameOfFunction().Name()
	)

	f := tracer.StartWithGinContext(c, funcName)
	defer f(tracer.Attributes{
		"err":        &err,
		"input":      &input,
		"statusCode": &statusCode,
	})

	if shouldBindQueryErr := c.ShouldBindQuery(input); shouldBindQueryErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "c.ShouldBindWith()"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", input),
		).Error(err.Error())
		statusCode = http.StatusBadRequest
		err = api.Malformed(shouldBindQueryErr)
		util.ResponseWithType(c, statusCode, err)
		return
	}

	verifiedFilename, verifiedFrom := false, false
	for _, f := range getLogFiles(requestID) {
		if f.Name == input.Filename {
			verifiedFilename = true
			break
		}
	}

	for _, pp := range walkPP {
		if pp == input.From {
			verifiedFrom = true
			break
		}
	}

	if !verifiedFilename || !verifiedFrom {
		zap.L().With(
			zap.String(cnt.Controller, "if verified"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", input),
		).Error("filename or from are not support")
		statusCode = http.StatusBadRequest
		err = tkErr.New(cnt.AdminControllerLogFileNotFoundErr)
		util.ResponseWithType(c, statusCode, err)
		return
	}
	if input.Attachment {
		// c.Writer.Header().Set("Content-Type", "application/octet-stream")
		c.Writer.Header().Set("Cache-Control", "no-cache")
		c.Writer.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", input.Filename))
	}

	c.File(filepath.Join(mviper.GetString(input.From), input.Filename))

}
