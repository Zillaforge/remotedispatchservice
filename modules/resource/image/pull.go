package image

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/utility"
	"context"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type PullInput struct {
	ProjectID              string
	ResourceID             string
	RawURL                 string
	Host                   string
	Username               string
	Password               string
	DockerDaemonSocketPath string
	Path                   string
	_                      struct{}
}

type PullOutput struct {
	TarFilePath string
	_           struct{}
}

/*
Pull 將 Image 由 Registry 下載至 Docker Daemon 中，
並且轉換成 Tar 檔後將 Image 從 Docker Daemon 移除。

errors:
- 16000000(internal server error)
- 1602004(image name is invalid)
*/
func Pull(ctx context.Context, input *PullInput) (output *PullOutput, err error) {
	var (
		requestID = utility.MustGetContextRequestID(ctx)
	)
	ctx, f := tracer.StartWithContext(
		ctx,
		tkUtils.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"input":  &input,
		"output": &output,
		"err":    &err,
	})

	uri, parseErr := url.Parse(input.RawURL)
	if parseErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "url.Parse(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("rawURL", input.RawURL),
		).Error(parseErr.Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr).WithInner(parseErr)
	}

	// 取得 Repository 與 Tag
	splitPath := strings.Split(uri.Path, ":")
	if len(splitPath) != 2 {
		zap.L().With(
			zap.String(cnt.Module, "strings.Split(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("s", uri.Path),
		).Error(cnt.ResourceModuleImageNameIsInvalidErr.Message())
		return nil, tkErr.New(cnt.ResourceModuleImageNameIsInvalidErr)
	}
	// URI 格式為 crm://14735dfa-5553-46cc-b4bd-405e711b223f/rnaseq-nf:v1.2.1
	// 因此 uri.Host 即為 14735dfa-5553-46cc-b4bd-405e711b223f
	// 但是有部分情況不是 UUID 格式如：crm://tci240904/nginx:1.7.8
	// 因此這邊改用 uri.Host
	repository := fmt.Sprintf("%s/%s", uri.Host, strings.TrimPrefix(splitPath[0], "/"))
	tag := splitPath[1]

	// 下載 Image
	pullImageInput := &PullImageInput{
		ResourceID:             input.ResourceID,
		ProjectID:              input.ProjectID,
		Repository:             repository,
		Tag:                    tag,
		Host:                   input.Host,
		Username:               input.Username,
		Password:               input.Password,
		DockerDaemonSocketPath: input.DockerDaemonSocketPath,
		Path:                   filepath.Join(input.Path, input.ResourceID),
	}
	pullImageAndArchiveTarFileOutput, pullImageAndArchiveTarFileErr := PullImageAndArchiveTarFile(ctx, pullImageInput)
	if pullImageAndArchiveTarFileErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "PullImageAndArchiveTarFile(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", pullImageInput),
		).Error(pullImageAndArchiveTarFileErr.Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr)
	}

	// 刪除 Image
	removeImageInput := &RemoveImageInput{
		ProjectID:              input.ProjectID,
		Repository:             repository,
		Tag:                    tag,
		Host:                   input.Host,
		DockerDaemonSocketPath: input.DockerDaemonSocketPath,
	}
	if removeImageErr := RemoveImage(ctx, removeImageInput); removeImageErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "RemoveImage(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", removeImageInput),
		).Error(removeImageErr.Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr)
	}
	return &PullOutput{
		TarFilePath: pullImageAndArchiveTarFileOutput.TarFilaPath,
	}, nil
}
