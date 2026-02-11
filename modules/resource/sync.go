package resource

import (
	cnt "RemoteDispatchService/constants"
	dpCom "RemoteDispatchService/modules/dispatch/common"
	"RemoteDispatchService/modules/rclone"
	"RemoteDispatchService/modules/resource/image"
	"RemoteDispatchService/utility"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"path/filepath"

	"go.uber.org/zap"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type syncInput struct {
	Host       string
	ResourceID string
	ProjectID  string
	URI        string
	Info       *MigrateInfo
	_          struct{}
}

type syncOutput struct {
	JobID          int
	IsImage        bool
	ImageDirectory string
	_              struct{}
}

/*
sync 執行檔案搬遷任務，
若 Source 的 Type 為 *dpCom.Local 則呼叫 Rclone Sync 將 Resource 來源端所有檔案同步到 Provider 目的端指定目錄。
若 Source 的 Type 為 *dpCom.Registry 則呼叫先將 Image 由 Registry Pull 後呼叫 Rclone CopyFile 將 Resource 來源端檔案同步到 Provider 目的端指定目錄。

errors:
- 16000000(internal server error)
- 16020001(uri format %s is invalid)
- 16020003(provider type is not supported)
- 16020005(resource type is not supported)
*/
func sync(ctx context.Context, input *syncInput) (output *syncOutput, err error) {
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

	switch resource := input.Info.Source.(type) {
	case *dpCom.Local:
		rcloneSyncInput := &rclone.SyncInput{
			Host:               input.Host,
			CreateEmptySrcDirs: "true",
			Async:              true,
		}
		uri, parseErr := url.Parse(input.URI)
		if parseErr != nil {
			zap.L().With(
				zap.String(cnt.Module, "url.Parse(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.String("rawURL", input.URI),
			).Error(parseErr.Error())
			return nil, tkErr.New(cnt.ModuleInternalServerErr).WithInner(parseErr)
		}
		// 搬移來源端目錄位置規則如： des://mnt/exchange/14735dfa-5553-46cc-b4bd-405e711b223f/mybucket
		rcloneSyncInput.SrcFS = fmt.Sprintf("%s:%s", resource.Name, filepath.Join(resource.Path, input.ProjectID, uri.Path))

		switch provider := input.Info.Destination.(type) {
		case *dpCom.SFTP:
			// 搬移至目的端目錄位置規則如： slurm://work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/data/c672cb77-39ea-11ef-8eb0-0800275aa132.data
			rcloneSyncInput.DstFS = fmt.Sprintf("%s:%s", provider.Name, filepath.Join(provider.Path, input.ProjectID, "data", fmt.Sprintf("%s.data", input.ResourceID)))
		default:
			// Destination 僅支援 *dpCom.SFTP 類型
			return nil, tkErr.New(cnt.ResourceModuleProviderTypeIsNotSupportedErr)
		}

		rcloneSyncOutput, rcloneSyncErr := rclone.Sync(ctx, rcloneSyncInput)
		if rcloneSyncErr != nil {
			// 收到 16000000 與 16040000 錯誤代碼皆回傳 Internal Server Error
			zap.L().With(
				zap.String(cnt.Module, "rclone.Sync(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", rcloneSyncInput),
			).Error(rcloneSyncErr.Error())
			return nil, tkErr.New(cnt.ResourceModuleProviderTypeIsNotSupportedErr)
		}
		return &syncOutput{
			JobID:   rcloneSyncOutput.JobID,
			IsImage: false,
		}, nil
	case *dpCom.Registry:
		pullInput := &image.PullInput{
			ProjectID:              input.ProjectID,
			ResourceID:             input.ResourceID,
			RawURL:                 input.URI,
			Host:                   resource.Host,
			Username:               resource.Username,
			Password:               resource.Password,
			DockerDaemonSocketPath: resource.DockerDaemonSocketPath,
			Path:                   resource.Path,
		}
		pullOutput, pullErr := image.Pull(ctx, pullInput)
		if pullErr != nil {
			if e, ok := tkErr.IsError(pullErr); ok {
				switch e.Code() {
				case cnt.ResourceModuleImageNameIsInvalidErrCode:
					return nil, tkErr.New(cnt.ResourceModuleURIFormatIsInvalidErr, input.URI)
				}
			}
			zap.L().With(
				zap.String(cnt.Module, "image.Pull(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", pullInput),
			).Error(pullErr.Error())
			return nil, tkErr.New(cnt.ModuleInternalServerErr)
		}

		// 更新 Image 容量至資料庫 Resource 資料表的 Extra 欄位
		getCapacityInput := &rclone.GetCapacityInput{
			FS: fmt.Sprintf("%s:%s", resource.Name, filepath.Join(resource.Path, input.ResourceID)),
		}
		resourceExtra := &Extra{}
		getCapacityOutput, getCapacityErr := rclone.GetCapacity(ctx, getCapacityInput)
		if getCapacityErr != nil {
			zap.L().With(
				zap.String(cnt.Module, "rclone.GetCapacity(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", getCapacityInput),
			).Error(getCapacityErr.Error())
			return nil, tkErr.New(cnt.ModuleInternalServerErr)
		}

		// 轉換成 Resource Extra 欄位存取格式
		resourceExtra.Capacity = &Capacity{
			Bytes:    getCapacityOutput.Bytes,
			Count:    getCapacityOutput.Count,
			Sizeless: getCapacityOutput.Sizeless,
		}
		byteResourceExtra, marshalErr := json.Marshal(resourceExtra)
		if marshalErr != nil {
			zap.L().With(
				zap.String(cnt.Module, "json.Marshal(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", resourceExtra),
			).Error(marshalErr.Error())
			return nil, tkErr.New(cnt.ModuleInternalServerErr)
		}

		// 呼叫 UpdateResource gRPC 更新 Resource Capacity
		updateResourceInput := &pb.UpdateResourceInput{
			ID:    input.ResourceID,
			Extra: byteResourceExtra,
		}
		if _, updateResourceErr := rds.UpdateResource(updateResourceInput, ctx); updateResourceErr != nil {
			zap.L().With(
				zap.String(cnt.Module, "rds.UpdateResource(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", updateResourceInput),
			).Error(updateResourceErr.Error())
			return nil, tkErr.New(cnt.ModuleInternalServerErr)
		}

		// 搬移 Image 來源端位置規則如： crm://mnt/system/images/8babc544-4c9b-4451-8d83-3a21f88007d6/8babc544-4c9b-4451-8d83-3a21f88007d6.image.tar
		rcloneCopyFileInput := &rclone.CopyFileInput{
			Host:      input.Host,
			SrcFS:     fmt.Sprintf("%s:/", resource.Name),
			SrcRemote: pullOutput.TarFilePath,
			Async:     true,
		}
		switch provider := input.Info.Destination.(type) {
		case *dpCom.SFTP:
			// 搬移 Image 至目的端目錄位置規則如： slurm://work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/images/8babc544-4c9b-4451-8d83-3a21f88007d6.image.tar
			rcloneCopyFileInput.DstFS = fmt.Sprintf("%s:/", provider.Name)
			rcloneCopyFileInput.DstRemote = filepath.Join(provider.Path, input.ProjectID, "images", fmt.Sprintf("%s.image.tar", input.ResourceID))
		default:
			// Destination 僅支援 *dpCom.SFTP 類型
			return nil, tkErr.New(cnt.ResourceModuleProviderTypeIsNotSupportedErr)
		}

		rcloneCopyFileOutput, rcloneCopyFileErr := rclone.CopyFile(ctx, rcloneCopyFileInput)
		if rcloneCopyFileErr != nil {
			zap.L().With(
				zap.String(cnt.Module, "rclone.CopyFile(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", rcloneCopyFileInput),
			).Error(rcloneCopyFileErr.Error())
			return
		}
		return &syncOutput{
			JobID:          rcloneCopyFileOutput.JobID,
			IsImage:        true,
			ImageDirectory: resource.Path,
		}, nil
	default:
		// Source 僅支援 *dpCom.Local 與 *dpCom.Registry 類型
		return nil, tkErr.New(cnt.ResourceModuleResourceTypeIsNotSupportedErr)
	}
}
