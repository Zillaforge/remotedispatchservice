package constants

import tkErr "github.com/Zillaforge/toolkits/errors"

const (
	// 1200xxxx: Middleware

	MidInternalServerErrorErrCode     = 12000000
	MidInternalServerErrorErrMsg      = "internal server error"
	MidPermissionDeniedErrCode        = 12000001
	MidPermissionDeniedErrMsg         = "permission denied"
	MidUserHasBeenFrozenErrCode       = 12000002
	MidUserHasBeenFrozenErrMsg        = "the user has been frozen, please contact administrator"
	MidMembershipHasBeenFrozenErrCode = 12000003
	MidMembershipHasBeenFrozenErrMsg  = "the membership has been frozen, please contact tenant of admin"
	MidProjectNotFoundErrCode         = 12000004
	MidProjectNotFoundErrMsg          = "project (%s) not found"
	MidIncorrectFormatErrCode         = 12000005
	MidIncorrectFormatErrMsg          = "incorrect format of authentication"
	MidNotAllowNamespaceErrCode       = 12000006
	MidNotAllowNamespaceErrMsg        = "namespace not allow"
	MidResourceNotFoundErrCode        = 12000007
	MidResourceNotFoundErrMsg         = "resource not found"
	MidFlavorNotFoundErrCode          = 12000008
	MidFlavorNotFoundErrMsg           = "flavor not found"
	MidSkeletonNotFoundErrCode        = 12000009
	MidSkeletonNotFoundErrMsg         = "skeleton not found"
	MidTaskNotFoundErrCode            = 12000010
	MidTaskNotFoundErrMsg             = "task not found"
	MidJobNotFoundErrCode             = 12000011
	MidJobNotFoundErrMsg              = "job not found"
)

var (
	// 1200xxxx: Middleware

	// 12000000(internal server error)
	MidInternalServerErrorErr = tkErr.Error(MidInternalServerErrorErrCode, MidInternalServerErrorErrMsg)
	// 12000001(permission denied)
	MidPermissionDeniedErr = tkErr.Error(MidPermissionDeniedErrCode, MidPermissionDeniedErrMsg)
	// 12000002(the user has been frozen, please contact administrator)
	MidUserHasBeenFrozenErr = tkErr.Error(MidUserHasBeenFrozenErrCode, MidUserHasBeenFrozenErrMsg)
	// 12000003(the membership has been frozen, please contact tenant of admin)
	MidMembershipHasBeenFrozenErr = tkErr.Error(MidMembershipHasBeenFrozenErrCode, MidMembershipHasBeenFrozenErrMsg)
	// 12000004(project (%s) not found)
	MidProjectNotFoundErr = tkErr.Error(MidProjectNotFoundErrCode, MidProjectNotFoundErrMsg)
	// 12000005(incorrect format of authentication)
	MidIncorrectFormatErr = tkErr.Error(MidIncorrectFormatErrCode, MidIncorrectFormatErrMsg)
	// 12000006(namespace (%s) not allow)
	MidNotAllowNamespaceErr = tkErr.Error(MidNotAllowNamespaceErrCode, MidNotAllowNamespaceErrMsg)
	// 12000007(resource not found)
	MidResourceNotFoundErr = tkErr.Error(MidResourceNotFoundErrCode, MidResourceNotFoundErrMsg)
	// 12000008(flavor not found)
	MidFlavorNotFoundErr = tkErr.Error(MidFlavorNotFoundErrCode, MidFlavorNotFoundErrMsg)
	// 12000009(skeleton not found)
	MidSkeletonNotFoundErr = tkErr.Error(MidSkeletonNotFoundErrCode, MidSkeletonNotFoundErrMsg)
	// 12000010(task not found)
	MidTaskNotFoundErr = tkErr.Error(MidTaskNotFoundErrCode, MidTaskNotFoundErrMsg)
	// 12000011(job not found)
	MidJobNotFoundErr = tkErr.Error(MidJobNotFoundErrCode, MidJobNotFoundErrMsg)
)
