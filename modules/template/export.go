package template

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/modules/template/common"
	"RemoteDispatchService/utility"
	"bytes"
	"context"
	"text/template"

	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (t *Template) Export(ctx context.Context, input *common.ExportInput) (output *common.ExportOutput, err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input":  &input,
		"output": &output,
		"error":  &err,
	})

	baseTemplate, err := template.New(input.Kind).Funcs(template.FuncMap{"defaultNull": defaultVal}).Option("missingkey=default").Parse(input.Source)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Module, "template.New(...).Parse(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("kind", input.Kind),
			zap.Any("Source", input.Source),
		).Error(err.Error())
		return output, tkErr.New(cnt.ModuleInternalServerErr).WithInner(err)
	}

	// collect template date
	collectTemplateDataOutput, err := t.kind.CollectTemplateData(ctx)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Module, "t.kind.CollectTemplateData(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("TemplateKind", t.kind),
		).Error(err.Error())
		return output, tkErr.New(cnt.ModuleCollectTemplateErr).WithInner(err)
	}

	// execute template
	var buf bytes.Buffer
	if err = baseTemplate.Execute(&buf, collectTemplateDataOutput); err != nil {
		zap.L().With(
			zap.String(cnt.Module, "baseTemplate.Execute(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("data", t),
		).Error(err.Error())
		return output, tkErr.New(cnt.ModuleExportTemplateFailedErr).WithInner(err)
	}
	output = &common.ExportOutput{
		Data: buf.Bytes(),
	}
	return
}

func defaultVal(val interface{}, defaultValue interface{}) interface{} {
	if val != nil {
		return val
	}
	return defaultValue
}
