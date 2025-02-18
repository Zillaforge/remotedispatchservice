package constants

import tkErr "pegasus-cloud.com/aes/toolkits/errors"

const (
	EventInternalServerErrCode               = 13030000
	EventInternalServerErrMsg                = "internal server error"
	EventSenderMalformedInputErrCode         = 13030001
	EventSenderMalformedInputErrMsg          = "invalid format of request input"
	EventResourceNotFoundErrCode             = 13030002
	EventResourceNotFoundErrMsg              = "resource not found"
	EventResourceIsMigratingErrCode          = 13030003
	EventResourceIsMigratingErrMsg           = "resource is migrating, it could not be deleted"
	EventResourceStateCannotBeMigrateErrCode = 13030004
	EventResourceStateCannotBeMigrateErrMsg  = "resource current state can't be migrate"
	EventResourceStateCannotBeRemoveErrCode  = 13030005
	EventResourceStateCannotBeRemoveErrMsg   = "resource current state can't be remove"
)

var (
	// 130300: event

	// 13030000(internal server error)
	EventInternalServerErr = tkErr.Error(EventInternalServerErrCode, EventInternalServerErrMsg)
	// 13030001(invalid format of request input)
	EventSenderMalformedInputErr = tkErr.Error(EventSenderMalformedInputErrCode, EventSenderMalformedInputErrMsg)
	// 13030002(resource not found)
	EventResourceNotFoundErr = tkErr.Error(EventResourceNotFoundErrCode, EventResourceNotFoundErrMsg)
	// 13030003(resource is migrating, it could not be deleted)
	EventResourceIsMigratingErr = tkErr.Error(EventResourceIsMigratingErrCode, EventResourceIsMigratingErrMsg)
	// 13030004(resource current state can't be migrate)
	EventResourceStateCannotBeMigrateErr = tkErr.Error(EventResourceStateCannotBeMigrateErrCode, EventResourceStateCannotBeMigrateErrMsg)
	// 13030005(resource current state can't be remove)
	EventResourceStateCannotBeRemoveErr = tkErr.Error(EventResourceStateCannotBeRemoveErrCode, EventResourceStateCannotBeRemoveErrMsg)
)
