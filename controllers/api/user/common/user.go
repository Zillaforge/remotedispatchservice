package common

type User struct {
	ID          string `json:"id"`
	Account     string `json:"account"`
	DisplayName string `json:"displayName"`
	_           struct{}
}
