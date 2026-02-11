package image

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/utility"
	"context"
	"os"

	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type DeleteTarFileInput struct {
	Path string
	_    struct{}
}

/*
DeleteTarFile 將指定 Image Tar 檔。

errors:
- 16000000(internal server error)
*/
func DeleteTarFile(ctx context.Context, input *DeleteTarFileInput) (err error) {
	var (
		requestID = utility.MustGetContextRequestID(ctx)
	)
	_, f := tracer.StartWithContext(
		ctx,
		tkUtils.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"input": &input,
		"err":   &err,
	})
	if removeErr := os.RemoveAll(input.Path); removeErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "client.RemoveAll(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("name", input.Path),
		).Error(removeErr.Error())
		return tkErr.New(cnt.ModuleInternalServerErr).WithInner(removeErr)
	}
	return nil
}
