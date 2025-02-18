package template

import (
	"context"
)

type Kind interface {
	GetName() string
	CollectTemplateData(ctx context.Context) (output map[string]interface{}, err error)
}

type Template struct {
	kind Kind
}

func (t *Template) SetTemplateKind(kind Kind) {
	t.kind = kind
}
