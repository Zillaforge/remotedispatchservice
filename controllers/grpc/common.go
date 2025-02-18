package grpc

import (
	// "RemoteDispatchService/utility/querydecoder"
	"reflect"

	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/utility/querydecoder"

	"google.golang.org/protobuf/types/known/emptypb"
	cCnt "pegasus-cloud.com/aes/remotedispatchserviceclient/constants"
	tkError "pegasus-cloud.com/aes/toolkits/errors"
)

// A generic empty message that you can re-use to avoid defining duplicated
var EmptyPb = &emptypb.Empty{}

func WhereErrorParser(input error) error {
	return whereErrorParser(reflect.ValueOf(input))
}
func whereErrorParser(v reflect.Value) error {
	switch v.Kind() {
	case reflect.Map:
		for _, key := range v.MapKeys() {
			return whereErrorParser(reflect.ValueOf(v.MapIndex(key).Interface()))
		}
	case reflect.Struct:
		switch err := v.Interface().(type) {
		case querydecoder.UnknownKeyError:
			return tkError.New(cCnt.GRPCWhereBindingErr).With("field", err.Key)
		case querydecoder.RegexError:
			return tkError.New(cCnt.GRPCWhereBindingErr).WithInner(err)
		}
	}
	return nil
}

// ErrorParser ...
func ErrorParser(input error, args ...interface{}) error {
	if tkErr, ok := tkError.IsError(input); ok {
		switch tkErr.Code() {
		case cnt.StorageResourceNotFoundErrCode:
			return tkError.New(cCnt.GRPCResourceNotFoundErr)
		case cnt.StorageResourceInUseErrCode:
			return tkError.New(cCnt.GRPCResourceAlreadyInUseErr)
		}
	}
	return tkError.New(cCnt.GRPCInternalServerErr)
}
