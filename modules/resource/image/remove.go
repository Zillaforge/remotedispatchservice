package image

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/utility"
	"context"
	"fmt"

	docker "github.com/fsouza/go-dockerclient"
	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type RemoveImageInput struct {
	ProjectID  string
	Repository string
	Tag        string

	Host                   string
	DockerDaemonSocketPath string
	_                      struct{}
}

/*
RemoveImage 將指定 Image 從 Docker Daemon 中移除。

errors:
- 16000000(internal server error)
*/
func RemoveImage(ctx context.Context, input *RemoveImageInput) (err error) {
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

	socketEndpoint := fmt.Sprintf("unix://%s", input.DockerDaemonSocketPath)
	client, newClientErr := docker.NewClient(socketEndpoint)
	if newClientErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "docker.NewClient(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("endpoint", socketEndpoint),
		).Error(newClientErr.Error())
		return tkErr.New(cnt.ModuleInternalServerErr).WithInner(newClientErr)
	}
	imageName := fmt.Sprintf("%s/%s:%s", input.Host, input.Repository, input.Tag)
	if removeImageErr := client.RemoveImageExtended(imageName, docker.RemoveImageOptions{
		Force: true,
	}); removeImageErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "client.RemoveImage(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("name", imageName),
		).Error(removeImageErr.Error())
		return tkErr.New(cnt.ModuleInternalServerErr).WithInner(removeImageErr)
	}
	return nil
}
