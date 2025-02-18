package services

import (
	cnt "RemoteDispatchService/constants"
	"fmt"
	"reflect"

	"go.uber.org/zap"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

type Service struct {
	Kind string
	Conn interface{}
}

const (
	_iamKind           string = "iam"
	_redisSentinelKind string = "redis_sentinel"
)

var ServiceMap = make(map[string]*Service)

func InitServices() (err error) {
	zap.L().Info("initial upstream services")
	for _, service := range mviper.Get("services").([]interface{}) {
		if service == nil {
			continue
		}
		s := interface2map(service)
		for _, key := range []string{"name", "kind"} {
			if s[key] == nil {
				return tkErr.New(cnt.ServiceNameIsRequiredErr)
			}
			if key == "name" {
				if reflect.TypeOf(s[key]).Kind() != reflect.String {
					return tkErr.New(cnt.ServiceNameMustBeAStringErr)
				}
				if ServiceMap[s["name"].(string)] != nil {
					return fmt.Errorf(cnt.ServiceNameIsRepeatedErrMsg)
				}
			}
		}
		switch s["kind"] {
		case _iamKind:
			UnmarshalIAM(s)
		case _redisSentinelKind:
			UnmarshalRedisSentinel(s)
		}
	}
	return nil
}

func interface2map(input interface{}) (m map[string]interface{}) {
	m = make(map[string]interface{})

	val := reflect.ValueOf(input)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Kind() == reflect.Map {
		for _, e := range val.MapKeys() {
			if k, ok := e.Interface().(string); ok {
				m[k] = val.MapIndex(e).Interface()
			}
		}
	}
	return
}
