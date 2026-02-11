package log

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/api"
	"RemoteDispatchService/utility"
	"io"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	cCnt "github.com/Zillaforge/remotedispatchserviceclient/constants"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type (
	GetLogInput struct {
		Path string `json:"path"`
		_    struct{}
	}
)

/*
GetLog 以每行為單位透過串流方式將 Log 內容寫入 Response Body。
*/
func GetLog(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &GetLogInput{
			// 將 JobID 與 Log 檔案名稱組合，格式如：f40f2ac3-98be-491f-abc7-4c4b1d4e8870/512.out
			// 並儲存在 input.Path 以方便後續在 tracer 中追蹤
			Path: filepath.Join(c.GetString(cnt.ParamJobID), c.Query("name")),
		}
		err error

		statusCode int = http.StatusOK
	)

	f := tracer.StartWithGinContext(c, funcName)
	defer f(tracer.Attributes{
		"input":      &input,
		"error":      &err,
		"statusCode": &statusCode,
	})

	// 解析 HTTP Request Query Params
	if shouldBindQueryErr := c.ShouldBindQuery(input); shouldBindQueryErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "c.ShouldBindQuery(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("obj", input),
		).Error(shouldBindQueryErr.Error())
		statusCode = http.StatusBadRequest
		err = api.Malformed(shouldBindQueryErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	// 呼叫 GetLog gRPC function 取得串流連線
	// 若帶入的 Log 檔案名稱不存在，則回傳錯誤訊息
	getLogsInput := &pb.GetLogInput{
		Path: input.Path,
	}
	getLogOutput, getLogErr := rds.GetLog(getLogsInput, c)
	if getLogErr != nil {
		if e, ok := tkErr.IsError(getLogErr); ok {
			switch e.Code() {
			case cCnt.GRPCLogFileNotFoundErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPILogFileNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.GetLog(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getLogsInput),
		).Error(getLogErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	// 使用 GetLog 中的串流連線呼叫 .Recv 函式依序取得 Log 內容，
	// 每次取得皆會透過 gin.Stream 方式將內容寫入 HTTP Response Body，
	// 直到收到 io.EOF 表示內容已讀取完畢
	c.Stream(func(w io.Writer) bool {
		recvOutput, recvErr := getLogOutput.Recv()
		if recvErr != nil {
			if e, ok := tkErr.IsError(recvErr); ok {
				switch e.Code() {
				case cCnt.GRPCLogFileNotFoundErrCode:
					statusCode = http.StatusBadRequest
					err = tkErr.New(cnt.AdminAPILogFileNotFoundErr)
					utility.ResponseWithType(c, statusCode, err)
					return false
				}
			}
			if recvErr == io.EOF {
				return false
			}
		}
		if recvOutput != nil {
			c.Writer.Write(append([]byte(recvOutput.Content), []byte("\n")...))
		}
		return true
	})
}
