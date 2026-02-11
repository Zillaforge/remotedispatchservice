package resource

import (
	auth "RemoteDispatchService/authentication"
	authCom "RemoteDispatchService/authentication/common"
	cnt "RemoteDispatchService/constants"
	fsmCore "RemoteDispatchService/modules/fsmhandler"
	"RemoteDispatchService/modules/lbmevents"
	"RemoteDispatchService/utility/fsm"
	"context"
	"encoding/json"
	"net/url"
	"path/filepath"

	"go.uber.org/zap"
	cCnt "github.com/Zillaforge/remotedispatchserviceclient/constants"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/littlebell"
	"github.com/Zillaforge/toolkits/mviper"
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
	CtxResourceID fsmCore.Context = "resource"
)

func init() {
	fsmCore.ResourceFSM = New(PendingState)
}

func New(initial string) *Handler {
	return &Handler{
		initial: initial,
	}
}

func (h *Handler) FSM(initial string) *fsm.FSM {
	f := fsm.New(CtxResourceID.String())

	// init all resource state
	f.NewState(PendingState)
	f.NewState(MigratingState)
	f.NewState(FailedState).Enter(h.callBackEnterFailedState())
	f.NewState(FinishedState)
	f.NewState(DeletingState)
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

	// finishedState ===(deleteEvent)===> queuingState
	f.NewEvent(DeleteEvent, FinishedState, QueuingState)

	// QueuingState ===(removeEvent)===> deletingState
	f.NewEvent(RemoveEvent, QueuingState, DeletingState)

	// failedState ===(deleteEvent)===> queuingState
	f.NewEvent(DeleteEvent, FailedState, QueuingState)

	// deletingState ===(errorEvent)===> failedState
	f.NewEvent(ErrorEvent, DeletingState, FailedState)

	// init resource all state transfer completed callback function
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

/*
Current 回傳 Resource 當前狀態

errors:
- 16000000(internal server error)
- 16020006(resource not found)
*/
func (h *Handler) Current(ctx context.Context, id string) (string, error) {
	ctx = context.WithValue(ctx, CtxResourceID, id)
	return h.getResourceStatus(ctx)
}

func (h *Handler) Event(ctx context.Context, id, event string, args ...interface{}) error {
	ctx = context.WithValue(ctx, CtxResourceID, id)

	state, err := h.getResourceStatus(ctx)
	if err != nil {
		return err
	}

	if event == FinishEvent ||
		event == ErrorEvent {
		// 取得 User ID
		getResourceInput := &pb.GetResourceInput{
			ID: id,
		}
		getResourceOutput, getResourceErr := rds.GetResource(getResourceInput, ctx)
		if getResourceErr != nil {
			zap.L().With(
				zap.String(cnt.Module, "rds.GetResource(...)"),
				zap.String(cnt.RequestID, id),
				zap.Any("input", getResourceInput),
			).Error(getResourceErr.Error())
			return tkErr.New(cnt.ModuleInternalServerErr)
		}

		// 事件觸發發送給 LBM
		eventBody := &lbmevents.MigrationCompletedEvent{}
		eventBody.With(lbmevents.MigrationCompleted{
			ResourceID:   getResourceOutput.ID,
			ResourceName: getResourceOutput.Name,
			Source: func(u string) string {
				uri, _ := url.Parse(u)
				return filepath.Join(getResourceOutput.ProjectID, uri.Path)
			}(getResourceOutput.URI),
			Type:      getResourceOutput.Type,
			UpdatedAt: getResourceOutput.UpdatedAt,
			Status: func(s string) string {
				switch s {
				case FinishEvent:
					return FinishedState
				case ErrorEvent:
					return FailedState
				default:
					return ""
				}
			}(event),
			Creator: func(i string) string {
				// 用 UserID 換 User 資訊
				getUserInput := &authCom.GetUserInput{
					ID:        i,
					Cacheable: false,
				}
				getUserOutput, getUserErr := auth.Use().GetUser(ctx, getUserInput)
				if getUserErr != nil {
					return "unknown"
				}
				return getUserOutput.DisplayName
			}(getResourceOutput.UserID),
			ExpiredAt: func(e *string) string {
				if e == nil {
					return "-"
				}
				return *getResourceOutput.ExpiredAt
			}(getResourceOutput.ExpiredAt),
			AvailabilityDistrict: mviper.GetString("RemoteDispatchService.scopes.availability_district"),
		})
		littlebell.Publish(ctx, &littlebell.LittleBellPublishInput{
			Target: getResourceOutput.UserID,
			Event:  eventBody,
		})
	}

	return h.FSM(state).Event(ctx, event, args...)
}

/*
Can 回傳是否當前狀態允許進行該事件

errors:
- 16000000(internal server error)
- 16020006(resource not found)
*/
func (h *Handler) Can(ctx context.Context, id, event string) (bool, error) {
	ctx = context.WithValue(ctx, CtxResourceID, id)

	state, getResourceStatusErr := h.getResourceStatus(ctx)
	if getResourceStatusErr != nil {
		return false, getResourceStatusErr
	}
	return h.FSM(state).Can(event), nil
}

func (h *Handler) updateResourceStatus(ctx context.Context, state string) error {
	updateResourceInput := &pb.UpdateResourceInput{
		ID:     CtxResourceID.Get(ctx),
		Status: state,
	}
	_, err := rds.UpdateResource(updateResourceInput, ctx)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Module, "rds.UpdateResource(...)"),
			zap.Any("updateResourceInput", updateResourceInput),
		).Error(err.Error())
		return err
	}

	return nil
}

/*
getResourceStatus 回傳 Resource 當前狀態

errors:
- 16000000(internal server error)
- 16020006(resource not found)
*/
func (h *Handler) getResourceStatus(ctx context.Context) (state string, err error) {
	getResourceInput := &pb.GetResourceInput{
		ID: CtxResourceID.Get(ctx),
	}
	getResourceOutput, getResourceErr := rds.GetResource(getResourceInput, ctx)
	if getResourceErr != nil {
		if e, ok := tkErr.IsError(getResourceErr); ok {
			switch e.Code() {
			case cCnt.GRPCResourceNotFoundErrCode:
				return "", tkErr.New(cnt.ResourceModuleResourceNotFoundErr)
			}
		}
		zap.L().With(
			zap.String(cnt.Module, "rds.GetResource(...)"),
			zap.Any("getResourceInput", getResourceInput),
		).Error(getResourceErr.Error())
		return "", tkErr.New(cnt.ModuleInternalServerErr)
	}
	return getResourceOutput.Status, nil
}

func (h *Handler) updateResourceErrorMessage(ctx context.Context, errMessage ErrMessage) error {
	// extra format ex: {"error":{"message":"resource limit"}}
	extra, _ := json.Marshal(Extra{ErrorMessage: &ErrorMessage{Message: errMessage}})
	updateResourceInput := &pb.UpdateResourceInput{
		ID:    CtxResourceID.Get(ctx),
		Extra: extra,
	}
	if _, err := rds.UpdateResource(updateResourceInput, ctx); err != nil {
		zap.L().With(
			zap.String(cnt.Module, "rds.UpdateResource(...)"),
			zap.Any("updateResourceInput", updateResourceInput),
		).Error(err.Error())
		return err
	}
	return nil
}
