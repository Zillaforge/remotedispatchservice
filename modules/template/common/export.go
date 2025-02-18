package common

type ExportInput struct {
	Kind   string
	Source string
}

type ExportOutput struct {
	Data []byte
}
