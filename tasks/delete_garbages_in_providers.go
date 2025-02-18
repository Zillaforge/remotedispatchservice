package tasks

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/modules/rclone"
	"RemoteDispatchService/utility"
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func DeleteGarbagesInProviders() (err error) {
	zap.L().Info(fmt.Sprintf("deleting garbages in providers at %s", time.Now().Format(time.RFC3339)))
	var (
		funcName  = tkUtils.NameOfFunction().Name()
		requestID = tracer.EmptyRequestID
	)
	ctx, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), funcName)
	defer f(tracer.Attributes{
		"err": &err,
	})

	// projectsInDBMap 存放已存在資料庫的 Projects
	projectsInDBMap := make(map[string]bool)
	// datasetsInDBMap 存放已存在資料庫的 Datasets
	datasetsInDBMap := make(map[string]bool)
	// imagesInDBMap 存放已存在資料庫的 Images
	imagesInDBMap := make(map[string]bool)
	// jobsInDBMap 存放已存在資料庫的 Jobs
	jobsInDBMap := make(map[string]bool)

	// 透過 ListResources gRPC function 取得所有 Resources
	listResourcesInput := &pb.ListInput{
		Limit:  -1,
		Offset: 0,
	}
	listResourcesOutput, listResourcesErr := rds.ListResources(listResourcesInput, ctx)
	if listResourcesErr != nil {
		zap.L().With(
			zap.String(cnt.Task, "rds.ListResources(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listResourcesInput),
		).Error(listResourcesErr.Error())
		return tkErr.New(cnt.TaskInternalServerErr)
	}
	for _, resource := range listResourcesOutput.Data {
		switch resource.Type {
		case cnt.ResourceTypeDataset:
			// 將存在資料庫的 Dataset Resource 以 ID 作為 Key 存放至 datasetsInDBMap 中
			datasetsInDBMap[resource.ID] = true
		case cnt.ResourceTypeImage:
			// 將存在資料庫的 Image Resource 以 ID 作為 Key 存放至 imagesInDBMap 中
			imagesInDBMap[resource.ID] = true
		default:
			continue
		}
		// 將存在資料庫的 Project 以 ID 作為 Key 存放至 projectsInDBMap 中
		projectsInDBMap[resource.ProjectID] = true
	}

	// 透過 ListJobs gRPC function 取得所有 Jobs
	listJobsInput := &pb.ListInput{
		Limit:  -1,
		Offset: 0,
	}
	listJobsOutput, listJobsErr := rds.ListJobs(listJobsInput, ctx)
	if listJobsErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "rds.ListJobs(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listJobsInput),
		).Error(listJobsErr.Error())
		return tkErr.New(cnt.TaskInternalServerErr)
	}
	for _, job := range listJobsOutput.Data {
		// 將存在資料庫的 Job 以 ID 作為 Key 存放至 jobsInDBMap 中
		// 若 Job.IsDeleted 為 true，視同已被刪除
		if job.IsDeleted {
			jobsInDBMap[job.ID] = true
		}
	}

	switch providers := mviper.Get("dispatch.providers").(type) {
	case []interface{}:
		for _, provider := range providers {
			for projectID := range projectsInDBMap {
				mapProvider := utility.Interface2map(provider)
				if _, ok := mapProvider["name"].(string); !ok {
					continue
				}
				mapTransmission := utility.Interface2map(mapProvider["transmission"])
				if _, ok := mapTransmission["path"].(string); !ok {
					continue
				}

				// 建立 deleteHandler
				dh := &deleteHandler{
					provider:        mapProvider["name"].(string),
					datasetsInDBMap: datasetsInDBMap,
					imagesInDBMap:   imagesInDBMap,
					jobsInDBMap:     jobsInDBMap,
				}

				// 刪除 Datasets
				if deleteDatasetsErr := dh.deleteDatasets(ctx, filepath.Join(mapTransmission["path"].(string), projectID, "data")); deleteDatasetsErr != nil {
					continue
				}

				// 刪除 Images
				if deleteImagesErr := dh.deleteImages(ctx, filepath.Join(mapTransmission["path"].(string), projectID, "images")); deleteImagesErr != nil {
					continue
				}

				// 刪除 Jobs
				if deleteJobsErr := dh.deleteJobs(ctx, filepath.Join(mapTransmission["path"].(string), projectID, "jobs")); deleteJobsErr != nil {
					continue
				}
			}
		}
	}
	return nil
}

type deleteHandler struct {
	provider        string
	datasetsInDBMap map[string]bool
	imagesInDBMap   map[string]bool
	jobsInDBMap     map[string]bool
	_               struct{}
}

func (h *deleteHandler) deleteDatasets(ctx context.Context, path string) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().Name()
		requestID = tracer.EmptyRequestID
	)
	ctx, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), funcName)
	defer f(tracer.Attributes{
		"err": &err,
	})

	// 透過 Rclone operations/list API 取得 <root>/<project>/data 目錄下的所有物件(包含目錄與檔案)
	listInput := &rclone.ListInput{
		FS:     fmt.Sprintf("%s:/", h.provider),
		Remote: path,
	}
	listOutput, listErr := rclone.List(ctx, listInput)
	if listErr != nil {
		zap.L().With(
			zap.String(cnt.Task, "rclone.List(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listInput),
		).Error(listErr.Error())
		return tkErr.New(cnt.TaskInternalServerErr)
	}
	for _, dataset := range listOutput.Entities {
		// 若資料庫不存在但 provider side 存在，則呼叫 Rclone operations/purge API 清除該目錄
		if !h.datasetsInDBMap[strings.TrimSuffix(dataset.Name, ".data")] {
			purgeInput := &rclone.PurgeInput{
				Host:   rclone.GetRandHost(),
				FS:     fmt.Sprintf("%s:/", h.provider),
				Remote: filepath.Join(path, dataset.Name),
				Async:  true,
			}
			if _, purgeErr := rclone.Purge(ctx, purgeInput); purgeErr != nil {
				zap.L().With(
					zap.String(cnt.Task, "rclone.Purge(...)"),
					zap.String(cnt.RequestID, requestID),
					zap.Any("input", purgeInput),
				).Error(purgeErr.Error())
				return tkErr.New(cnt.TaskInternalServerErr)
			}
			zap.L().Info(fmt.Sprintf("Deleted %s dataset ...", strings.TrimSuffix(dataset.Name, ".data")))
		}
	}
	return nil
}

func (h *deleteHandler) deleteImages(ctx context.Context, path string) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().Name()
		requestID = tracer.EmptyRequestID
	)
	ctx, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), funcName)
	defer f(tracer.Attributes{
		"err": &err,
	})

	// 透過 Rclone operations/list API 取得 <root>/<project>/images 目錄下的所有檔案
	listInput := &rclone.ListInput{
		FS:     fmt.Sprintf("%s:/", h.provider),
		Remote: path,
	}
	listOutput, listErr := rclone.List(ctx, listInput)
	if listErr != nil {
		zap.L().With(
			zap.String(cnt.Task, "rclone.List(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listInput),
		).Error(listErr.Error())
		return tkErr.New(cnt.TaskInternalServerErr)
	}
	for _, image := range listOutput.Entities {
		// 若資料庫不存在但 provider side 存在，則呼叫 Rclone operations/deletefile API 清除該檔案
		if !h.imagesInDBMap[strings.TrimSuffix(image.Name, ".image.tar")] {
			deleteFileInput := &rclone.DeleteFileInput{
				Host:   rclone.GetRandHost(),
				FS:     fmt.Sprintf("%s:/", h.provider),
				Remote: filepath.Join(path, image.Name),
				Async:  true,
			}
			if _, deleteFileErr := rclone.DeleteFile(ctx, deleteFileInput); deleteFileErr != nil {
				zap.L().With(
					zap.String(cnt.Task, "rclone.DeleteFile(...)"),
					zap.String(cnt.RequestID, requestID),
					zap.Any("input", deleteFileInput),
				).Error(deleteFileErr.Error())
				return tkErr.New(cnt.TaskInternalServerErr)
			}
			zap.L().Info(fmt.Sprintf("Deleted %s image ...", strings.TrimSuffix(image.Name, ".image.tar")))
		}
	}
	return nil
}

func (h *deleteHandler) deleteJobs(ctx context.Context, path string) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().Name()
		requestID = tracer.EmptyRequestID
	)
	ctx, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), funcName)
	defer f(tracer.Attributes{
		"err": &err,
	})

	// 透過 Rclone operations/list API 取得 <root>/<project>/jobs 目錄下的所有物件(包含目錄與檔案)
	listInput := &rclone.ListInput{
		FS:     fmt.Sprintf("%s:/", h.provider),
		Remote: path,
	}
	listOutput, listErr := rclone.List(ctx, listInput)
	if listErr != nil {
		zap.L().With(
			zap.String(cnt.Task, "rclone.List(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listInput),
		).Error(listErr.Error())
		return tkErr.New(cnt.TaskInternalServerErr)
	}
	for _, job := range listOutput.Entities {
		// 若資料庫不存在但 provider side 存在，則呼叫 Rclone operations/purge API 清除該目錄
		if !h.jobsInDBMap[strings.TrimSuffix(job.Name, ".job")] {
			purgeInput := &rclone.PurgeInput{
				Host:   rclone.GetRandHost(),
				FS:     fmt.Sprintf("%s:/", h.provider),
				Remote: filepath.Join(path, job.Name),
				Async:  true,
			}
			if _, purgeErr := rclone.Purge(ctx, purgeInput); purgeErr != nil {
				zap.L().With(
					zap.String(cnt.Task, "rclone.Purge(...)"),
					zap.String(cnt.RequestID, requestID),
					zap.Any("input", purgeInput),
				).Error(purgeErr.Error())
				return tkErr.New(cnt.TaskInternalServerErr)
			}
			zap.L().Info(fmt.Sprintf("Deleted %s job ...", strings.TrimSuffix(job.Name, ".job")))
		}
	}
	return nil
}
