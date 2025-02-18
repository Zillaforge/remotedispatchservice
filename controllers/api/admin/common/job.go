package common

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/modules/rclone"
	"context"
	"encoding/json"

	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
)

type Job struct {
	ID           string                      `json:"id"`
	OutputURI    string                      `json:"outputUri"`
	Provider     string                      `json:"provider"`
	RefTarget    string                      `json:"refTarget"`
	Status       string                      `json:"status"`
	TaskID       string                      `json:"taskId"`
	StartedAt    string                      `json:"startedAt"`
	EndedAt      string                      `json:"endedAt"`
	CreatedAt    string                      `json:"createdAt"`
	UpdatedAt    string                      `json:"updatedAt"`
	IsCalculated bool                        `json:"isCalculated"`
	IsDeleted    bool                        `json:"isDeleted"`
	IsTerminated bool                        `json:"isTerminated"`
	Transferring []rclone.TransferringStruct `json:"transferring"`
	_            struct{}
}

type JobInterface interface {
	ExtractByProto(ctx context.Context, proto *pb.JobInfo)
}

func (r *Job) ExtractByProto(ctx context.Context, proto *pb.JobInfo) {
	if proto == nil {
		return
	}
	r.ID = proto.ID
	if proto.OutputURI != nil {
		r.OutputURI = *proto.OutputURI
	}
	r.Provider = proto.Provider
	if proto.RefTarget != nil {
		r.RefTarget = *proto.RefTarget
	}
	r.Status = proto.Status
	r.TaskID = proto.TaskID
	if proto.StartedAt != nil {
		r.StartedAt = *proto.StartedAt
	}
	if proto.EndedAt != nil {
		r.EndedAt = *proto.EndedAt
	}
	r.CreatedAt = proto.CreatedAt
	r.UpdatedAt = proto.UpdatedAt

	for _, transferInfo := range proto.TransferringInfos {
		switch transferInfo.TransferringType {
		case cnt.MigrateResourceProgressType:
			getCoreStatsOutput := &rclone.GetCoreStatsOutput{}
			json.Unmarshal(transferInfo.Transferring, getCoreStatsOutput)
			r.Transferring = getCoreStatsOutput.Transferring
		}
	}

	r.IsCalculated = proto.IsCalculated
	r.IsDeleted = proto.IsDeleted
	r.IsTerminated = proto.IsTerminated
}
