package api

import (
	cnt "RemoteDispatchService/constants"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"time"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
)

var (
	bindingErrorList map[string]string
	_binding         = "binding"
	_timeFormat      = "timeformat"
	format           string
	timeFormatsMap   = map[string]string{
		"ansic":       time.ANSIC,
		"unixdate":    time.UnixDate,
		"rubydate":    time.RubyDate,
		"rfc822":      time.RFC822,
		"rfc822Z":     time.RFC822Z,
		"rfc850":      time.RFC850,
		"rfc1123":     time.RFC1123,
		"rfc1123Z":    time.RFC1123Z,
		"rfc3339":     time.RFC3339,
		"rfc3339Nano": time.RFC3339Nano,
		"kitchen":     time.Kitchen,
		"stamp":       time.Stamp,
		"stampmilli":  time.StampMilli,
		"stampmicro":  time.StampMicro,
		"stampnano":   time.StampNano,
	}
)

func init() {
	bindingErrorList = map[string]string{
		"EOF": "invalid content",

		// normal
		"UserId:required":    "userId is required",
		"ProjectId:required": "projectId is required",

		// model
		"ID:required_without_all": "model id or related information is required",
		"Name:required_without":   "model id or related information is required",
		"ID:excluded_with":        "only one of model id or related information is required",
		"Name:excluded_with":      "only one of model id or related information is required",

		"File:required_without":     "file or filepath is required",
		"Filepath:required_without": "file or filepath is required",
		"File:excluded_with":        "only one of file or filepath is required",
		"Filepath:excluded_with":    "only one of file or filepath is required",

		"IssuedAt:timeformat":  "The issued time format is not RFC3339",
		"IssuedAt:timeafter":   "The issued time need after current time",
		"ExpiredAt:timeformat": "The expired time format is not RFC3339",
		"ExpiredAt:timeafter":  "The expired time need after current time",
		"ExpiredAt:timebefore": "The issued time need before expired time with param or before current time",
		"Extra:required":       "extra is required",

		// system
		"Filename:required": "filename is required",
		"From:required":     "from is required",

		// flavor
		"Nodes:required":        "metadata nodes is required",
		"TasksPerNode:required": "metadata tasks_per_node is required",
		"CPUsPerTask:required":  "metadata cpu_per_task is required",
		"MemoryPerCPU:required": "metadata memory_per_cpu is required",
		"GPUPerNode:required":   "metadata gpu_per_node is required",
		"Partition:required":    "metadata partition is required",

		// task
		"SkeletonType:required": "skeletonType is required",
		"FlavorID:required":     "flavorId is required",
		"Provider:required":     "provider is required",
		"Name:required":         "name is required",
		"Command:required":      "command is required",
	}
}

func init() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterValidation("timeformat", timeFormat, true)
		v.RegisterValidation("timeafter", timeAfter, true)
		v.RegisterValidation("timebefore", timeBefore, true)
	} else {
		fmt.Println("Validator Register FAILED.")
	}
}

func timeFormatExtractor(field reflect.StructField) string {
	tag := field.Tag.Get(_binding)
	bindingSlice := strings.Split(tag, ",")
	for _, s1 := range bindingSlice {
		if strings.Contains(s1, _timeFormat) {
			if timeFormatSlice := strings.Split(s1, "="); timeFormatSlice[0] == _timeFormat {
				if len(timeFormatSlice) <= 1 {
					break
				}
				format = timeFormatSlice[1]
				break
			}
		}
	}

	if v, ok := timeFormatsMap[format]; ok {
		return v
	} else {
		return ""
	}
}

func getTimeFormatAndField(fl validator.FieldLevel) (string, bool) {
	field, ok := reflect.TypeOf(fl.Parent().Interface()).FieldByName(fl.FieldName())
	if !ok {
		return "", false
	}

	if field.Type.Kind() == reflect.Ptr && reflect.ValueOf(fl.Parent().Interface()).FieldByName(fl.FieldName()).IsNil() {
		return "", true
	}

	format := timeFormatExtractor(field)
	if format == "" {
		return "", false
	}

	return format, true
}

func timeFormat(fl validator.FieldLevel) bool {
	format, valid := getTimeFormatAndField(fl)
	if !valid {
		return false
	}
	if format == "" {
		return true
	}

	if fl.Field().String() == "" {
		return true
	}

	_, parseTimeErr := time.Parse(format, fl.Field().String())
	if parseTimeErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "time.Parse(...)"),
			zap.String("Param", fl.Field().String()),
		).Error(parseTimeErr.Error())
		return false
	}
	return true
}

func timeAfter(fl validator.FieldLevel) bool {
	format, valid := getTimeFormatAndField(fl)
	if !valid {
		return false
	}
	if format == "" {
		return true
	}

	if fl.Field().String() == "" {
		return true
	}
	if fl.Param() != "" {
		if fl.Parent().FieldByName(fl.Param()).IsValid() {
			f1TimeFormat, _ := time.Parse(format, fl.Field().String())
			paramTimeFormat, _ := time.Parse(format, fl.Parent().FieldByName(fl.Param()).String())
			return paramTimeFormat.After(f1TimeFormat)
		} else {
			return false
		}
	}

	timeFormat, _ := time.Parse(format, fl.Field().String())
	return !time.Now().UTC().After(timeFormat)
}

func timeBefore(fl validator.FieldLevel) bool {
	format, valid := getTimeFormatAndField(fl)
	if !valid {
		return false
	}
	if fl.Field().String() == "" {
		return true
	}
	if fl.Param() != "" {
		if fl.Parent().FieldByName(fl.Param()).IsValid() {
			f1TimeFormat, _ := time.Parse(format, fl.Field().String())
			paramTimeFormat, _ := time.Parse(format, fl.Parent().FieldByName(fl.Param()).String())
			return paramTimeFormat.Before(f1TimeFormat)
		} else {
			return true
		}
	}
	timeFormat, _ := time.Parse(format, fl.Field().String())
	return time.Now().UTC().Before(timeFormat)
}

func Malformed(err error) error {
	if eMessage := shouldBindErrorParser(reflect.ValueOf(err)); eMessage != nil {
		var innerError error

		if val, ok := bindingErrorList[*eMessage]; ok {
			innerError = fmt.Errorf(val)
		} else {
			innerError = fmt.Errorf(*eMessage)
		}
		return tkErr.New(cnt.AdminControllerSenderMalformedInputErr, innerError)
	}
	return tkErr.New(cnt.AdminControllerSenderMalformedInputErr).WithInner(err)
}

func shouldBindErrorParser(v reflect.Value) *string {
	switch v.Kind() {
	case reflect.Ptr:
		if v.Type().Implements(reflect.TypeOf((*validator.FieldError)(nil)).Elem()) { // validation error
			field := v.MethodByName("Field").Call([]reflect.Value{})[0].String()
			tag := v.MethodByName("Tag").Call([]reflect.Value{})[0].String()
			key := fmt.Sprintf("%s:%s", field, tag)
			return &key
		}
		switch err := v.Interface().(type) {
		case *json.UnmarshalTypeError: // type error
			key := fmt.Sprintf("%s must be %s", err.Field, err.Type)
			return &key
		case *json.SyntaxError: // json format error
			key := "EOF"
			return &key
		case error:
			if errors.Is(err, io.EOF) { // empty message body
				key := "EOF"
				return &key
			}
		}
		return shouldBindErrorParser(v.Elem())
	case reflect.Slice:
		return shouldBindErrorParser(v.Index(0).Elem())
	default:
		return nil
	}
}
