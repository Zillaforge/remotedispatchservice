package common

type MountPath struct {
	ResourceID string  `json:"resourceId"`
	Path       *string `json:"path"`
	_          struct{}
}
