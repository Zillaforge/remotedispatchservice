package constants

import (
	"fmt"
	"strconv"
)

/*
ServiceID: an int [ 0 - 99 ]
Service.ID 註冊後就無法更改，要是要更改請要通知 UI/UX Team或 Nokia Du(杜岳霖)
註冊 ServiceID請至 gitlab wiki 表格
(<gitlab-url>/aes/pegasus-guide/pegasuscontainerimagebuilder/-/wikis/develop-environment-(docker-compose)#serviceid-table)

actionIDRange: 代表 ActionID 的數量上限
如果 actionIDRange 是 1000, 代表 ActionID: [ 0 - 999 ] + serviceID * 1000
Ex: serviceID = 14, actionIDRange = 1000, ActionID: [ 14000 - 14999 ]
*/
const (
	serviceID     = 26
	actionIDRange = 1000
)

var (
	accessLoggerInfoNameMap map[string]*AccessLoggerInfo = make(map[string]*AccessLoggerInfo)
	accessLoggerInfoIDMap   map[int]*AccessLoggerInfo    = make(map[int]*AccessLoggerInfo)
)

type AccessLoggerInfo struct {
	// ID 固定正數值且不可以重複
	ID int
	// Name 須具備標準格式
	Name string
}

func new(id int, name string) AccessLoggerInfo {
	if id >= actionIDRange || id < 0 {
		id = id % actionIDRange
	}
	id = id + serviceID*actionIDRange
	alInfo := AccessLoggerInfo{id, name}

	if _, exist := accessLoggerInfoNameMap[alInfo.Name]; exist {
		panic(fmt.Sprintf("access logger name is duplicate: %s", alInfo.Name))
	}
	if _, exist := accessLoggerInfoIDMap[alInfo.ID]; exist {
		panic(fmt.Sprintf("access logger id is duplicate: %d", alInfo.ID))
	}
	accessLoggerInfoNameMap[alInfo.Name] = &alInfo
	accessLoggerInfoIDMap[alInfo.ID] = &alInfo
	return alInfo
}

func GetAccessLoggerInfo(name string) *AccessLoggerInfo {
	if v, ok := accessLoggerInfoNameMap[name]; ok {
		return v
	}
	return nil
}

func InsertNewAccessLoggerInfo(actionName string, actionID int) AccessLoggerInfo {
	return new(actionID, actionName)
}

func GetAccessLoggerServiceIDStr() string {
	return strconv.Itoa(serviceID)
}

// AccessLoggerInfo 是用來收集 RESTful API的事件名稱與數字編號的關係。
//
// AccessLoggerInfo.Name須有特定格式來作為不同資源區分。格式會採用如下
//
// <category name>:<operation or action name>
//
// 目前已知的 <category name> 有： user, admin, system分別表示 使用者RESTful
// 管理者RESTful以及系統類型
//
// 特別注意：
// 1). AccessLoggerInfo.ID 註冊後就無法更改，要是要更改請要通知 UI/UX Team或 Nokia Du(杜岳霖)
//

var (
	// Category name : system
	// CategoryName=system通常運作於系統本身或使用者/管理者的間接行為。
	// e.g. SysAsyncPublishProcess AccessLoggerInfo = new(999, "system:SysAsyncPublishProcess")
	SystemGetDetailVersions       AccessLoggerInfo = new(900, "system:GetDetailVersions")
	SystemGetSystemConfigurations AccessLoggerInfo = new(901, "system:GetSystemConfigurations")
	SystemListLogs                AccessLoggerInfo = new(902, "system:ListLogs")
	SystemDownloadLog             AccessLoggerInfo = new(903, "system:DownloadLog")
	SystemGetScopes               AccessLoggerInfo = new(904, "system:GetScopes")
	MetricsGetMetrics             AccessLoggerInfo = new(905, "system:GetMetrics")

	// Category name: user
	// 運作於使用者 RESTful API的動作，都需要為 `user:`開頭的前綴
	// e.g. UserVersion AccessLoggerInfo = new(200, "user:Version")
	UserVersion                AccessLoggerInfo = new(200, "user:Version")
	UserCreateResource         AccessLoggerInfo = new(201, "user:CreateResource")
	UserListResources          AccessLoggerInfo = new(202, "user:ListResources")
	UserGetResource            AccessLoggerInfo = new(203, "user:GetResource")
	UserUpdateResource         AccessLoggerInfo = new(204, "user:UpdateResource")
	UserDeleteResource         AccessLoggerInfo = new(205, "user:DeleteResource")
	UserSyncResource           AccessLoggerInfo = new(206, "user:SyncResource")
	UserCreateTask             AccessLoggerInfo = new(207, "user:CreateTask")
	UserListTasks              AccessLoggerInfo = new(208, "user:ListTasks")
	UserGetTask                AccessLoggerInfo = new(209, "user:GetTask")
	UserUpdateTask             AccessLoggerInfo = new(210, "user:UpdateTask")
	UserDeleteTask             AccessLoggerInfo = new(211, "user:DeleteTask")
	UserCreateJobByTask        AccessLoggerInfo = new(212, "user:CreateJobByTask")
	UserListJobsByTask         AccessLoggerInfo = new(213, "user:ListJobsByTask")
	UserGetJobByTask           AccessLoggerInfo = new(214, "user:GetJobByTask")
	UserTerminateJobByTask     AccessLoggerInfo = new(215, "user:TerminateJobByTask")
	UserDeleteJobByTask        AccessLoggerInfo = new(216, "user:DeleteJobByTask")
	UserListLogs               AccessLoggerInfo = new(217, "user:ListLogs")
	UserGetLog                 AccessLoggerInfo = new(218, "user:GetLog")
	UserAddResourcesToTask     AccessLoggerInfo = new(219, "user:AddResourcesToTask")
	UserRemoveResourceFromTask AccessLoggerInfo = new(220, "user:RemoveResourceFromTask")
	UserListSkeletons          AccessLoggerInfo = new(221, "user:ListSkeletons")
	UserGetSkeleton            AccessLoggerInfo = new(222, "user:GetSkeleton")
	UserListFlavors            AccessLoggerInfo = new(223, "user:ListFlavors")
	UserGetFlavor              AccessLoggerInfo = new(224, "user:GetFlavor")

	// Category name: admin
	// 運作於管理者 RESTful API的動作，都需要為 `admin:`開頭的前綴
	// Start ID from 300
	AdminVersions               AccessLoggerInfo = new(300, "admin:Versions")
	AdminCreateFlavor           AccessLoggerInfo = new(301, "admin:CreateFlavor")
	AdminListFlavors            AccessLoggerInfo = new(302, "admin:ListFlavors")
	AdminGetFlavor              AccessLoggerInfo = new(303, "admin:GetFlavor")
	AdminUpdateFlavor           AccessLoggerInfo = new(304, "admin:UpdateFlavor")
	AdminDeleteFlavor           AccessLoggerInfo = new(305, "admin:DeleteFlavor")
	AdminListSkeletons          AccessLoggerInfo = new(306, "admin:ListSkeletons")
	AdminCreateSkeleton         AccessLoggerInfo = new(307, "admin:CreateSkeleton")
	AdminGetSkeleton            AccessLoggerInfo = new(308, "admin:GetSkeleton")
	AdminUpdateSkeleton         AccessLoggerInfo = new(309, "admin:UpdateSkeleton")
	AdminDeleteSkeleton         AccessLoggerInfo = new(310, "admin:DeleteSkeleton")
	AdminCreateResource         AccessLoggerInfo = new(311, "admin:CreateResource")
	AdminListResources          AccessLoggerInfo = new(312, "admin:ListResources")
	AdminGetResource            AccessLoggerInfo = new(313, "admin:GetResource")
	AdminUpdateResource         AccessLoggerInfo = new(314, "admin:UpdateResource")
	AdminDeleteResource         AccessLoggerInfo = new(315, "admin:DeleteResource")
	AdminSyncResource           AccessLoggerInfo = new(316, "admin:SyncResource")
	AdminCreateTask             AccessLoggerInfo = new(317, "admin:CreateTask")
	AdminListTasks              AccessLoggerInfo = new(318, "admin:ListTasks")
	AdminGetTask                AccessLoggerInfo = new(319, "admin:GetTask")
	AdminUpdateTask             AccessLoggerInfo = new(320, "admin:UpdateTask")
	AdminDeleteTask             AccessLoggerInfo = new(321, "admin:DeleteTask")
	AdminCreateJobByTask        AccessLoggerInfo = new(322, "admin:CreateJobByTask")
	AdminListJobsByTask         AccessLoggerInfo = new(323, "admin:ListJobsByTask")
	AdminGetJobByTask           AccessLoggerInfo = new(324, "admin:GetJobByTask")
	AdminTerminateJobByTask     AccessLoggerInfo = new(325, "admin:TerminateJobByTask")
	AdminDeleteJobByTask        AccessLoggerInfo = new(326, "admin:DeleteJobByTask")
	AdminListLogs               AccessLoggerInfo = new(327, "admin:ListLogs")
	AdminDownloadLog            AccessLoggerInfo = new(328, "admin:DownloadLog")
	AdminAddResourcesToTask     AccessLoggerInfo = new(329, "admin:AddResourcesToTask")
	AdminRemoveResourceFromTask AccessLoggerInfo = new(330, "admin:RemoveResourceFromTask")
)
