package main

import (
	"desktop-demo/docs"
	"desktop-demo/internal/config"
	"desktop-demo/internal/controller"
	"desktop-demo/internal/model"
	"desktop-demo/internal/repository"
	"desktop-demo/internal/service"
	"desktop-demo/router"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {

	// 1. 加载配置
	if err := config.LoadConfig(); err != nil {
		log.Fatal("加载配置失败:", err)
	}
	cfg := config.GetConfig()

	// 2. 连接数据库
	dsn := cfg.Database.DSN()
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("数据库连接失败:", err)
	}

	// 3. 自动迁移
	if err := db.AutoMigrate(&model.User{}); err != nil {
		log.Fatal("迁移失败:", err)
	}

	// // 3. 初始化数据（可选）
	// var count int64
	// db.Model(&model.User{}).Count(&count)
	// if count == 0 {
	// 	db.Create(&[]model.User{
	// 		{Name: "张三", Age: 20},
	// 		{Name: "李四", Age: 25},
	// 		{Name: "王五", Age: 30},
	// 	})
	// }

	// 4. 依赖注入
	userRepo := repository.NewUserRepository(db)
	userSvc := service.NewUserService(userRepo)
	userCtrl := controller.NewUserController(userSvc)

	authSvc := service.NewAuthService(userRepo)
	authCtrl := controller.NewAuthController(authSvc)

	// 5. 设置 Swagger 信息（可从配置读取）
	docs.SwaggerInfo.Title = "用户管理 API"
	docs.SwaggerInfo.Description = "基于 Gin 的用户管理服务"
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Host = "localhost" + cfg.Server.Port
	docs.SwaggerInfo.BasePath = "/api"
	docs.SwaggerInfo.Schemes = []string{"http"}
	// 5. 启动路由
	r := router.SetupRouter(userCtrl, authCtrl)
	r.Run(":8085")
}
