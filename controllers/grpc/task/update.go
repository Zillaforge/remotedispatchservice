package task

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/utility"
	"context"
	"encoding/json"
	"path/filepath"

	"go.uber.org/zap"
	"golang.org/x/exp/slices"
	cCnt "github.com/Zillaforge/remotedispatchserviceclient/constants"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

/*
UpdateTask 呼叫 UpdateTask Storage Function 在資料庫中針對某筆 Task 更新其資訊

errors:
- 14000000(internal server error)
- 14040005(task's output mount paths need absolute path)
*/
func (m *Method) UpdateTask(ctx context.Context, input *pb.UpdateTaskInput) (output *pb.TaskInfo, err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(
		tracer.Attributes{
			"input":  &input,
			"output": &output,
			"error":  &err,
		},
	)

	updateInput := &common.UpdateTaskInput{
		ID: input.ID,
		UpdateData: &common.TaskUpdateInfo{
			Command:     input.Command,
			Description: input.Description,
			Webhook:     input.Webhook,
			IsDeleted:   input.IsDeleted,
		},
	}

	if input.Environments == nil {
		// 取得當前的環境變數作為 input.Environments
		getTaskInput := &pb.GetTaskInput{
			ID: input.ID,
		}
		getTaskOutput, getTaskErr := rds.GetTask(getTaskInput, ctx)
		if getTaskErr != nil {
			zap.L().With(
				zap.String(cnt.Controller, "rds.GetTask(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", getTaskInput),
			).Error(getTaskErr.Error())
			return nil, getTaskErr
		}
		input.Environments = append(input.Environments, getTaskOutput.Environments...)
	} else {
		// input.Environments 若不包含 SLURM_GET_USER_ENV=1 則加入 SLURM_GET_USER_ENV=1
		if !slices.Contains(input.Environments, "SLURM_GET_USER_ENV=1") {
			input.Environments = append(input.Environments, "SLURM_GET_USER_ENV=1")
		}
	}

	bytesEnvironments, marshalErr := json.Marshal(input.Environments)
	if marshalErr != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "json.Marshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", input.OutputMountPaths),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}
	updateInput.UpdateData.Environments = bytesEnvironments

	if len(input.OutputMountPaths) != 0 {
		// 檢查output_mount_paths 必須都是絕對路徑
		for _, path := range input.OutputMountPaths {
			if !filepath.IsAbs(path) {
				err = tkErr.New(cCnt.GRPCTaskOutputMountPathsNeedAbsolutePathErr)
				zap.L().With(
					zap.String(cnt.GRPC, "check output_mount_paths is abs"),
					zap.String(cnt.RequestID, requestID),
					zap.String("path", path),
				).Error(err.Error())
				return
			}
		}

		// OutputMountPaths 由 []string 轉 JSON
		bytesOutputMountPaths, marshalErr := json.Marshal(input.OutputMountPaths)
		if marshalErr != nil {
			zap.L().With(
				zap.String(cnt.GRPC, "json.Marshal(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", input.OutputMountPaths),
			).Error(err.Error())
			return nil, tkErr.New(cCnt.GRPCInternalServerErr)
		}
		updateInput.UpdateData.OutputMountPaths = bytesOutputMountPaths
	}

	if err = storages.Use().UpdateTask(ctx, updateInput); err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().UpdateTask(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("updateInput", updateInput),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	return m.GetTask(ctx, &pb.GetTaskInput{ID: input.ID})
}
