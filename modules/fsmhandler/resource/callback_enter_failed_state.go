package resource

import (
	"RemoteDispatchService/utility"
	"RemoteDispatchService/utility/fsm"
	"context"

	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (h *Handler) callBackEnterFailedState() func(context.Context, *fsm.Event) {
	return func(ctx context.Context, e *fsm.Event) {
		var (
			funcName   = tkUtils.NameOfFunction().Name()
			requestID  = utility.MustGetContextRequestID(ctx)
			resourceID = CtxResourceID.Get(ctx)
		)

		ctx, f := tracer.StartWithContext(ctx, funcName)
		defer f(
			tracer.Attributes{
				"requestID":  &requestID,
				"resourceID": &resourceID,
			},
		)
		// if args contains ErrMessage
		for _, v := range e.Args {
			if errMessage, ok := v.(ErrMessage); ok {
				// update err message to db extra column
				h.updateResourceErrorMessage(ctx, errMessage)
			}
		}
	}
}
