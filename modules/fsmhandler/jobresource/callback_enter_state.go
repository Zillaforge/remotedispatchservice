package jobresource

import (
	"RemoteDispatchService/utility"
	"RemoteDispatchService/utility/fsm"
	"context"

	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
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
