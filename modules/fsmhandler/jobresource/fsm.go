package jobresource

import (
	cnt "RemoteDispatchService/constants"
	fsmCore "RemoteDispatchService/modules/fsmhandler"
	"RemoteDispatchService/utility/fsm"
	"context"
	"encoding/json"

	"go.uber.org/zap"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
)

type (
	Callback func(*Handler) fsm.Callback

	Handler struct {
		initial string
	}

	ErrMessage   string
	ErrorMessage struct {
		Message ErrMessage `json:"message"`
	}
	Extra struct {
		ErrorMessage *ErrorMessage `json:"error"`
	}
)

const (
	CtxJobResourceID fsmCore.Context = "jobResource"
)

func init() {
	fsmCore.JobResourceFSM = New(PendingState)
}

func New(initial string) *Handler {
	return &Handler{
		initial: initial,
	}
}

func (h *Handler) FSM(initial string) *fsm.FSM {
	f := fsm.New(CtxJobResourceID.String())

	// init all job resource state
	f.NewState(PendingState)
	f.NewState(MigratingState)
	f.NewState(FailedState).Enter(h.callBackEnterFailedState())
	f.NewState(FinishedState)
	f.NewState(QueuingState)

	// init all event transfer

	// pendingState ===(syncEvent)===> queuingState
	f.NewEvent(SyncEvent, PendingState, QueuingState)

	// queuingState ===(migrateEvent)===> migratingState
	f.NewEvent(MigrateEvent, QueuingState, MigratingState)

	// migratingState ===(errorEvent)===> failedState
	f.NewEvent(ErrorEvent, MigratingState, FailedState)

	// migratingState ===(finishEvent)===> finishedState
	f.NewEvent(FinishEvent, MigratingState, FinishedState)

	// FailedState ===(syncEvent)===> queuingState
	f.NewEvent(SyncEvent, FailedState, QueuingState)

	// finishedState ===(syncEvent)===> queuingState
	f.NewEvent(SyncEvent, FinishedState, QueuingState)

	// init job resource all state transfer completed callback function
	f.EnterState(h.callbackEnterState())

	if err := f.Submit(initial); err != nil {
		panic(err.Error())
	}
	return f
}

func (h *Handler) Name() string {
	return h.FSM(h.initial).Name()
}

func (h *Handler) States() []string {
	return h.FSM(h.initial).States()
}

func (h *Handler) Events() []string {
	return h.FSM(h.initial).Events()
}

func (h *Handler) VisualizeWithType() (string, error) {
	return h.FSM(h.initial).VisualizeWithType(fsm.MERMAID)
}

func (h *Handler) Current(ctx context.Context, id string) (string, error) {
	ctx = context.WithValue(ctx, CtxJobResourceID, id)
	return h.getJobResourceStatus(ctx)
}

func (h *Handler) Event(ctx context.Context, id, event string, args ...interface{}) error {
	ctx = context.WithValue(ctx, CtxJobResourceID, id)

	state, err := h.getJobResourceStatus(ctx)
	if err != nil {
		return err
	}
	return h.FSM(state).Event(ctx, event, args...)
}

func (h *Handler) Can(ctx context.Context, id, event string) (bool, error) {
	ctx = context.WithValue(ctx, CtxJobResourceID, id)

	state, err := h.getJobResourceStatus(ctx)
	if err != nil {
		return false, err
	}
	return h.FSM(state).Can(event), nil
}

func (h *Handler) updateJobResourceStatus(ctx context.Context, state string) error {
	updateJobResourceInput := &pb.UpdateJobResourceInput{
		ID:     CtxJobResourceID.Get(ctx),
		Status: state,
	}
	_, err := rds.UpdateJobResource(updateJobResourceInput, ctx)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Module, "rds.UpdateJobResource(...)"),
			zap.Any("updateJobResourceInput", updateJobResourceInput),
		).Error(err.Error())
		return err
	}

	return nil
}

func (h *Handler) getJobResourceStatus(ctx context.Context) (state string, err error) {

	getJobResourceInput := &pb.GetJobResourceInput{
		ID: CtxJobResourceID.Get(ctx),
	}
	getJobResourceOutput, err := rds.GetJobResource(getJobResourceInput, ctx)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Module, "rds.GetJobResource(...)"),
			zap.Any("getJobResourceInput", getJobResourceInput),
		).Error(err.Error())
		return "", err
	}

	return getJobResourceOutput.Status, nil
}

func (h *Handler) updateJobResourceErrorMessage(ctx context.Context, errMessage ErrMessage) error {
	// extra format ex: {"error":{"message":"resource limit"}}
	extra, _ := json.Marshal(Extra{ErrorMessage: &ErrorMessage{Message: errMessage}})
	updateJobResourceInput := &pb.UpdateJobResourceInput{
		ID:    CtxJobResourceID.Get(ctx),
		Extra: extra,
	}
	if _, err := rds.UpdateJobResource(updateJobResourceInput, ctx); err != nil {
		zap.L().With(
			zap.String(cnt.Module, "rds.UpdateJobResource(...)"),
			zap.Any("updateJobResourceInput", updateJobResourceInput),
		).Error(err.Error())
		return err
	}
	return nil
}
