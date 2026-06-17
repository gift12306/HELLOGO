package router

import (
	"desktop-demo/docs" // 导入生成的docs包
	"desktop-demo/internal/controller"
	"desktop-demo/internal/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRouter(
	userCtrl *controller.UserController,
	authCtrl *controller.AuthController,
) *gin.Engine {
	r := gin.Default()
	r.Static("/static", "./static")

	// Swagger 路由
	docs.SwaggerInfo.BasePath = "/api"
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api")
	{
		// 认证相关
		api.POST("/register", authCtrl.Register)
		api.POST("/login", authCtrl.Login)

		// 用户管理（公开查询）
		api.GET("/users", userCtrl.ListUsers)
		api.POST("/user", userCtrl.CreateUser)

		// 需要认证的分组
		authGroup := api.Group("/")
		authGroup.Use(middleware.AuthMiddleware())
		{
			authGroup.PUT("/user/:id", userCtrl.UpdateUser)
			authGroup.DELETE("/user/:id", userCtrl.DeleteUser)
		}
	}
	return r
}
