package common

type GetProjectInput struct {
	ID        string
	Cacheable bool
}

type GetProjectOutput struct {
	ID          string
	DisplayName string
	Frozen      bool
	Extra       map[string]interface{}
}
