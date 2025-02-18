package jobresource

import (
	cnt "RemoteDispatchService/constants"
	dpCom "RemoteDispatchService/modules/dispatch/common"
	"RemoteDispatchService/modules/rclone"
	"RemoteDispatchService/utility"
	"context"
	"fmt"
	"net/url"
	"path/filepath"

	"go.uber.org/zap"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type copyInput struct {
	Host      string
	JobID     string
	ProjectID string
	URI       string
	Type      string
	Info      *MigrateInfo
	_         struct{}
}

type copyOutput struct {
	JobID int
	_     struct{}
}

/*
errors:
- 16000000(internal server error)
- 16010006(provider type is not supported)
- 16020005(resource type is not supported)
- 16060000(type is invalid)
*/
func copy(ctx context.Context, input *copyInput) (output *copyOutput, err error) {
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

	switch provider := input.Info.Source.(type) {
	case *dpCom.SFTP:
		rcloneCopyInput := &rclone.CopyInput{
			Host:  input.Host,
			Async: true,
		}

		switch input.Type {
		case cnt.JobResourceTypeLog:
			// 搬移來源端目錄位置規則如： slurm://work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/3d63a2ea-e4b7-4a8b-98ff-8633b3ad7849.job/logs
			rcloneCopyInput.SrcFS = fmt.Sprintf("%s:%s", provider.Name, filepath.Join(provider.Path, input.ProjectID, "jobs", fmt.Sprintf("%s.job", input.JobID), "logs"))
		case cnt.JobResourceTypeResult:
			// 搬移來源端目錄位置規則如： slurm://work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/3d63a2ea-e4b7-4a8b-98ff-8633b3ad7849.job/volumes
			rcloneCopyInput.SrcFS = fmt.Sprintf("%s:%s", provider.Name, filepath.Join(provider.Path, input.ProjectID, "jobs", fmt.Sprintf("%s.job", input.JobID), "volumes"))
		default:
			// Type 僅支援 logs 與 result 兩種類型
			return nil, tkErr.New(cnt.JobResourceModuleTypeIsInvalidErr)
		}

		uri, parseErr := url.Parse(input.URI)
		if err != nil {
			zap.L().With(
				zap.String(cnt.Module, "url.Parse(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.String("rawURL", input.URI),
			).Error(parseErr.Error())
			return nil, tkErr.New(cnt.ModuleInternalServerErr).WithInner(parseErr)
		}
		switch resource := input.Info.Destination.(type) {
		case *dpCom.Local:
			switch input.Type {
			case cnt.JobResourceTypeLog:
				// 搬移目的端目錄位置規則如： des://mnt/system/logs/mylog.out
				rcloneCopyInput.DstFS = fmt.Sprintf("%s:%s", resource.Name, filepath.Join(mviper.GetString("dispatch.system_path"), "logs", input.JobID))
			case cnt.JobResourceTypeResult:
				// 搬移目的端目錄位置規則如： des://mnt/exchange/14735dfa-5553-46cc-b4bd-405e711b223f/mybucket/629e3a1d-f743-4efe-b583-817ffd323a21.job/myfolder/myfile
				rcloneCopyInput.DstFS = fmt.Sprintf("%s:%s", resource.Name, filepath.Join(resource.Path, input.ProjectID, uri.Path, fmt.Sprintf("%s.job", input.JobID)))
				rcloneCopyInput.CreateEmptySrcDirs = true
			default:
				// Type 僅支援 logs 與 result 兩種類型
				return nil, tkErr.New(cnt.JobResourceModuleTypeIsInvalidErr)
			}
		default:
			// Type 僅支援 *dpCom.Local 類型
			return nil, tkErr.New(cnt.ResourceModuleResourceTypeIsNotSupportedErr)
		}

		rcloneCopyOutput, rcloneCopyErr := rclone.Copy(ctx, rcloneCopyInput)
		if rcloneCopyErr != nil {
			zap.L().With(
				zap.String(cnt.Module, "rclone.Copy(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", rcloneCopyInput),
			).Error(rcloneCopyErr.Error())
			return nil, tkErr.New(cnt.ModuleInternalServerErr)
		}
		return &copyOutput{
			JobID: rcloneCopyOutput.JobID,
		}, nil
	default:
		return nil, tkErr.New(cnt.DispatchModuleProviderTypeIsNotSupportedErr)
	}
}
