package server

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/eventpublish"
	mid "RemoteDispatchService/middlewares/api"
	"path"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	tkMid "github.com/Zillaforge/toolkits/middleware"
	"github.com/Zillaforge/toolkits/mviper"
)

func router() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	if mviper.GetBool("RemoteDispatchService.developer") {
		gin.SetMode(gin.DebugMode)
	}
	router := gin.New()
	router.UseRawPath = true
	router.UnescapePathValues = false
	router.Use(mid.GinLogger)
	router.Use(cors.New(cors.Config{
		AllowOrigins:     mviper.GetStringSlice("RemoteDispatchService.http.access_control.allow_origins"),
		AllowMethods:     mviper.GetStringSlice("RemoteDispatchService.http.access_control.allow_methods"),
		AllowHeaders:     mviper.GetStringSlice("RemoteDispatchService.http.access_control.allow_headers"),
		ExposeHeaders:    mviper.GetStringSlice("RemoteDispatchService.http.access_control.expose_headers"),
		AllowCredentials: mviper.GetBool("RemoteDispatchService.http.access_control.allow_credentials"),
	}))

	router.Use(mid.APIOperationMiddleware, tkMid.RequestIDGenerator, mid.SetExtraHeaders, mid.AccessLoggerMiddleware)
	// Base Path: /rds/api/v1
	rootRG := router.Group(path.Join(cnt.APIPrefix, cnt.APIVersion))
	enableUserRemoteDispatchServiceRouter(rootRG.Group(""))
	enableAdminRemoteDispatchServiceRouter(rootRG.Group("admin"))
	eventpublish.EnableHTTPRouters(rootRG)

	return router
}
