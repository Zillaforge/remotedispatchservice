package grpc

import (
	cnt "RemoteDispatchService/constants"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/toolkits/tracer"
)

func (c *core) GetVersion() (v string) {
	ctx, f := tracer.StartWithContext(tracer.StartEntryContext(tracer.EmptyRequestID), "Get Version")
	defer f(nil)
	getVersionOutput, err := c.handler.GetVersion(ctx)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Plugin, "c.handler.GetVersion(...)"),
		).Error(err.Error())
		return ""
	}
	return getVersionOutput.Version
}
