package common

import "context"

type ProgressInterface interface {
	Set(ctx context.Context, input *SetInput) (err error)

	/*
	Get 透過指定的 Key 取得對應的 Value。若不存在則回傳錯誤訊息。

	errors:
	- 16000000(internal server error)
	- 16050000(key not found)
	*/
	Get(ctx context.Context, input *GetInput) (output *GetOutput, err error)
	Delete(ctx context.Context, input *DeleteInput) (err error)
}
