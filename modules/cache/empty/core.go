package empty

import (
	proCom "RemoteDispatchService/modules/cache/common"
	"context"
)

type EmptyProvider struct {
	_ struct{}
}

func New() (p *EmptyProvider) {
	return &EmptyProvider{}
}

func (r *EmptyProvider) Delete(ctx context.Context, input *proCom.DeleteInput) (err error) {
	return nil
}

func (r *EmptyProvider) Set(ctx context.Context, input *proCom.SetInput) (err error) {
	return nil
}

func (r *EmptyProvider) Get(ctx context.Context, input *proCom.GetInput) (output *proCom.GetOutput, err error) {
	return nil, nil
}
