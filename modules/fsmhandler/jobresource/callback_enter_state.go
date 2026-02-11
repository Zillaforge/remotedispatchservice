package jobresource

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
			funcName      = tkUtils.NameOfFunction().Name()
			requestID     = utility.MustGetContextRequestID(ctx)
			jobResourceID = CtxJobResourceID.Get(ctx)
		)

		ctx, f := tracer.StartWithContext(ctx, funcName)
		defer f(
			tracer.Attributes{
				"requestID":     &requestID,
				"jobResourceID": &jobResourceID,
			},
		)
		// update current state to db
		h.updateJobResourceStatus(ctx, e.FSM.Current())
	}
}
