package resource

import (
	"RemoteDispatchService/utility"
	"RemoteDispatchService/utility/fsm"
	"context"

	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (h Handler) callbackEnterState() func(context.Context, *fsm.Event) {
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
		// update current state to db
		h.updateResourceStatus(ctx, e.FSM.Current())
	}
}
