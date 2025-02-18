package image

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/utility"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	docker "github.com/fsouza/go-dockerclient"
	"go.uber.org/zap"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

const _DownloadComplete string = "Download complete"
const _AlreadyExists string = "Already exists"
const _Extracting string = "Extracting"
const _Downloading string = "Downloading"

type ContainerRegistryManagementInput struct {
	Host                   string
	Username               string
	Password               string
	DockerDaemonSocketPath string
	_                      struct{}
}

type PullImageInput struct {
	ResourceID string
	ProjectID  string
	Repository string
	Tag        string

	Host                   string
	Username               string
	Password               string
	DockerDaemonSocketPath string
	Path                   string
	_                      struct{}
}

type PullImageOutput struct {
	TarFilaPath string
	_           struct{}
}

const CRMResourceType string = "crm"

/*
PullImageAndArchiveTarFile 將 Image 由 Registry 下載至 Docker Daemon 中，
並且轉換成 Tar 檔。

errors:
- 16000000(internal server error)
*/
func PullImageAndArchiveTarFile(ctx context.Context, input *PullImageInput) (output *PullImageOutput, err error) {
	var (
		requestID = utility.MustGetContextRequestID(ctx)
	)
	_, f := tracer.StartWithContext(
		ctx,
		tkUtils.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"input":  &input,
		"output": &output,
		"err":    &err,
	})

	// 使用 docker socket file 建立 client
	socketEndpoint := fmt.Sprintf("unix://%s", input.DockerDaemonSocketPath)
	client, newClientErr := docker.NewClient(socketEndpoint)
	if newClientErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "docker.NewClient(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("endpoint", socketEndpoint),
		).Error(newClientErr.Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr).WithInner(newClientErr)
	}

	// 下載 Image
	progressChannel := make(chan []byte)
	defer close(progressChannel)
	go handleProgress(ctx, input.ResourceID, requestID, progressChannel)
	pullImageOpts := docker.PullImageOptions{
		Repository:    fmt.Sprintf("%s/%s", input.Host, input.Repository),
		Tag:           input.Tag,
		OutputStream:  &progressOutput{ch: progressChannel},
		RawJSONStream: true,
	}
	pullImageAuth := docker.AuthConfiguration{
		Username:      input.Username,
		Password:      input.Password,
		ServerAddress: input.Host,
	}
	if pullImageErr := client.PullImage(pullImageOpts, pullImageAuth); pullImageErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "client.PullImage(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("opts", pullImageOpts),
			zap.Any("auth", pullImageAuth),
		).Error(pullImageErr.Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr).WithInner(pullImageErr)
	}

	// 若存放 Image Tar 檔的目錄不存在則建立
	if _, statErr := os.Stat(input.Path); os.IsNotExist(statErr) {
		if mkdirErr := os.MkdirAll(input.Path, 0755); mkdirErr != nil {
			zap.L().With(
				zap.String(cnt.Module, "os.MkdirAll(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.String("name", input.Path),
			).Error(mkdirErr.Error())
			return nil, tkErr.New(cnt.ModuleInternalServerErr).WithInner(mkdirErr)
		}
	}

	// 建立 Image Tar 檔
	tarName := fmt.Sprintf("%s.image.tar", input.ResourceID)
	file, createErr := os.Create(filepath.Join(input.Path, tarName))
	if createErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "os.Create(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("name", tarName),
		).Error(createErr.Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr).WithInner(createErr)
	}
	defer file.Close()

	// 將 Image 內容轉換並且存入 Image Tar 檔中
	exportImageOpts := docker.ExportImageOptions{
		Name:         fmt.Sprintf("%s/%s", input.Host, input.Repository),
		OutputStream: file,
	}
	if exportImageErr := client.ExportImage(exportImageOpts); exportImageErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "client.ExportImage(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("opts", exportImageOpts),
		).Error(exportImageErr.Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr).WithInner(exportImageErr)
	}
	return &PullImageOutput{
		TarFilaPath: filepath.Join(input.Path, tarName),
	}, nil
}

type PullImageProgressInfo struct {
	Summary Summary  `json:"summary"`
	Layers  []*Layer `json:"layers"`
	_       struct{}
}

type Layer struct {
	Status   string `json:"status"`
	Progress string `json:"progress"`
	ID       string `json:"id"`
	_        struct{}
}

type Summary struct {
	Percentage int `json:"percentage"`
	Total      int `json:"total"`
	Finished   int `json:"finished"`
	_          struct{}
}

type progressOutput struct {
	ch chan<- []byte
	_  struct{}
}

func (p *progressOutput) Write(data []byte) (int, error) {
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		p.ch <- []byte(line)
	}
	return len(data), nil
}

func handleProgress(ctx context.Context, resourceID, requestID string, ch <-chan []byte) {
	// pullImageProgressInfo 用於儲存當前 Image 所有 Layers 與 Summary 資訊
	// 最後將 pullImageProgressInfo 變數轉成 []byte 類別儲存至 Cache
	pullImageProgressInfo := PullImageProgressInfo{}
	for msg := range ch {
		if msg != nil {
			layerFromDocker := &Layer{}

			// 將每次收到來自 Docker 的 Stdout(JSON 格式)以結構化方式進行解析
			if unmarshalErr := json.Unmarshal(msg, layerFromDocker); unmarshalErr != nil {
				continue
			}

			if len(pullImageProgressInfo.Layers) == 0 {
				// 第一次 pullImageProgressInfo.Layers 尚未儲存任何 Layer 時，根據 Status 來統計 Finished 與 Total 數值
				switch layerFromDocker.Status {
				case _DownloadComplete, _AlreadyExists:
					// 若 Status 為 Pull complete 或 Already exists，則 Finished +1
					pullImageProgressInfo.Summary.Finished++
					fallthrough
				case _Downloading, _Extracting:
					// 所有 Status 皆 Total +1，且將 Layer 資訊加入到 pullImageProgressInfo 變數中
					pullImageProgressInfo.Summary.Total++
					pullImageProgressInfo.Layers = append(pullImageProgressInfo.Layers, layerFromDocker)
				}
			} else {
				// 第二次收到 Layer 資訊時，需要與已存在 pullImageProgressInfo 變數內的 Layer 進行比較
				for index, layerFromMemory := range pullImageProgressInfo.Layers {
					if layerFromMemory.ID == layerFromDocker.ID {
						// 若當前的 Layer 已經存在 pullImageProgressInfo 變數中，則更新期 Progress 與 Status
						layerFromMemory.Progress = layerFromDocker.Progress
						layerFromMemory.Status = layerFromDocker.Status
						switch layerFromDocker.Status {
						case _DownloadComplete:
							// 若當次將 Status 更新為 Pull completed，則 Finished +1
							pullImageProgressInfo.Summary.Finished++
						}
						break
					}
					if index == len(pullImageProgressInfo.Layers)-1 {
						// 若當前收到的 Layer 不存在 pullImageProgressInfo 變數時，則根據 Status 統計 Summary
						// 這邊處理方式與收到第一個 Layer 相同
						switch layerFromDocker.Status {
						case _DownloadComplete, _AlreadyExists:
							pullImageProgressInfo.Summary.Finished++
							fallthrough
						case _Extracting, _Downloading:
							pullImageProgressInfo.Summary.Total++
							pullImageProgressInfo.Layers = append(pullImageProgressInfo.Layers, layerFromDocker)
						}
					}
				}
			}
			// 若 Total 為 0 時，會發生系統計算 Percentage 的分母為 0，因此需要避開
			// 通常收到的第一個 Layer 都是 Image Name 而非正確的 Layer 資訊
			// 因此需要這個判斷式來防止錯誤發生
			if pullImageProgressInfo.Summary.Total == 0 {
				continue
			}

			// 以 Total 作為分母，Finished 作為分子，計算當前已上傳進度的百分比
			pullImageProgressInfo.Summary.Percentage = (pullImageProgressInfo.Summary.Finished * 100) / pullImageProgressInfo.Summary.Total

			bytePullImageProgressInfo, marshalErr := json.Marshal(pullImageProgressInfo)
			if marshalErr != nil {
				continue
			}
			// 呼叫 SetResourceProgress 更新 memkvdb
			setResourceProgressInput := &pb.SetResourceProgressInput{
				ID: resourceID,
				Data: &pb.ResourceProgressInfo{
					Type: cnt.PullImageResourceProgressType,
					Data: bytePullImageProgressInfo,
				},
			}
			if setResourceProgressErr := rds.SetResourceProgress(setResourceProgressInput, ctx); setResourceProgressErr != nil {
				zap.L().With(
					zap.String(cnt.Module, "rds.SetResourceProgress(...)"),
					zap.String(cnt.RequestID, requestID),
					zap.Any("input", setResourceProgressInput),
				).Error(setResourceProgressErr.Error())
			}
		}
	}
}
