package common

type GetInput struct {
	Key string
	_   struct{}
}

type GetOutput struct {
	Value []byte
	_     struct{}
}
