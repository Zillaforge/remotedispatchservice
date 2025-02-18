package slurm_restful

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/modules/template"
	templateCom "RemoteDispatchService/modules/template/common"
	"RemoteDispatchService/modules/template/kind/nextflow"
	"RemoteDispatchService/modules/template/kind/singularity"
	"RemoteDispatchService/utility"
	"context"
	"encoding/base64"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func (h Handler) getJobTemplate(ctx context.Context, input *getJobTemplateInput) (output *getJobTemplateOutput, err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input":  &input,
		"output": &output,
		"error":  &err,
	})
	output = &getJobTemplateOutput{}

	getSkeletonInput := &pb.GetSkeletonInput{ID: input.SkeletonID}
	getSkeletonOutput, err := rds.GetSkeleton(getSkeletonInput, ctx)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Executor, "rds.GetSkeleton(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("getSkeletonInput", getSkeletonInput),
		).Error(err.Error())
		return nil, tkErr.New(cnt.ExecutorInternalServerErr).WithInner(err)
	}
	// base64 decode source template
	sourceDecodeData, decodeStringErr := base64.StdEncoding.DecodeString(getSkeletonOutput.Source)
	if decodeStringErr != nil {
		zap.L().With(
			zap.String(cnt.Executor, "base64.StdEncoding.DecodeString(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("s", getSkeletonOutput.Source),
		).Error(decodeStringErr.Error())
		return nil, tkErr.New(cnt.ExecutorInternalServerErr).WithInner(decodeStringErr)
	}

	switch getSkeletonOutput.Type {
	case cnt.SkeletonTypeSingularity:
		//generate the template data
		t := template.Template{}
		templateKind := &singularity.Singularity{
			JobID:            input.JobID,
			TaskID:           input.TaskID,
			Partitions:       h.Partitions,
			ProviderWorkPath: h.ProviderWorkPath,
			AgentUserGroup:   h.UserGroup,
			AgentUsername:    h.Username,
			PreScript:        h.PreScript,
		}
		t.SetTemplateKind(templateKind)

		exportInput := &templateCom.ExportInput{
			Kind:   getSkeletonOutput.Type,
			Source: string(sourceDecodeData),
		}
		exportOutput, err := t.Export(ctx, exportInput)
		if err != nil {
			zap.L().With(
				zap.String(cnt.GRPC, "t.Export(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", exportInput),
			).Error(err.Error())
			return nil, tkErr.New(cnt.ExecutorInternalServerErr)
		}
		output.Body = exportOutput.Data
		output.Type = cnt.SkeletonTypeSingularity
		return output, nil
	case cnt.SkeletonTypeNextflow:
		//generate the template data
		t := template.Template{}
		templateKind := &nextflow.Nextflow{
			JobID:            input.JobID,
			TaskID:           input.TaskID,
			Partitions:       h.Partitions,
			ProviderWorkPath: h.ProviderWorkPath,
			AgentUserGroup:   h.UserGroup,
			AgentUsername:    h.Username,
			PreScript:        h.PreScript,
		}
		t.SetTemplateKind(templateKind)

		exportInput := &templateCom.ExportInput{
			Kind:   getSkeletonOutput.Type,
			Source: string(sourceDecodeData),
		}
		exportOutput, err := t.Export(ctx, exportInput)
		if err != nil {
			zap.L().With(
				zap.String(cnt.GRPC, "t.Export(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", exportInput),
			).Error(err.Error())
			return nil, tkErr.New(cnt.ExecutorInternalServerErr)
		}
		output.Type = cnt.SkeletonTypeNextflow
		output.Body = exportOutput.Data
	default:
		err = tkErr.New(cnt.ExecutorUnsupportedSkeletonTypeErr)
		zap.L().With(
			zap.String(cnt.Executor, "switch input.SkeletonType {...}"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("skeletonType", getSkeletonOutput.Type),
		).Error(err.Error())
		return nil, err
	}
	return
}
