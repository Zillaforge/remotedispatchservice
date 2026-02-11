package task

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/utility"
	"RemoteDispatchService/utility/querydecoder"
	"context"

	"go.uber.org/zap"
	cCnt "github.com/Zillaforge/remotedispatchserviceclient/constants"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

/*
ListTasks 呼叫 ListTasks Storage Function 取得符合條件的 Tasks 資訊

errors:
- 14000000(internal server error)
- 14000003(where binding error)
*/
func (m *Method) ListTasks(ctx context.Context, input *pb.ListInput) (output *pb.ListTasksOutput, err error) {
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
	output = &pb.ListTasksOutput{}

	whereInput := common.TaskWhere{}
	if shouldBindWhereSliceErr := querydecoder.ShouldBindWhereSlice(&whereInput, input.Where); shouldBindWhereSliceErr != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "querydecoder.ShouldBindWhereSlice(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input.where", input.Where),
		).Error(shouldBindWhereSliceErr.Error())
		return nil, tkErr.New(cCnt.GRPCWhereBindingErr).WithInner(shouldBindWhereSliceErr)
	}

	countInput := &common.CountTaskInput{
		Where: whereInput,
	}
	countOutput, err := storages.Use().CountTask(ctx, countInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().CountTask(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", countInput),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}
	output.Count = countOutput.Count

	listInput := &common.ListTasksInput{
		Pagination: common.Paginate(input.Limit, input.Offset),
		Where:      whereInput,
	}
	listOutput, err := storages.Use().ListTasks(ctx, listInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().ListTasks(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listInput),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	for _, task := range listOutput.Tasks {
		output.Data = append(output.Data, m.storage2pb(&task))
	}
	return
}
