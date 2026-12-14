package main

import (
	"Campus-errand-platform/config"
	"Campus-errand-platform/database"
	"Campus-errand-platform/handler"
	"Campus-errand-platform/middleware"
	"Campus-errand-platform/model"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	server := gin.Default()
	server.GET("/")
	cfg := config.Loadconfig()
	db := database.InitDB(cfg)

	server.POST("/api/regist", func(ctx *gin.Context) { handler.Regist(ctx, db, &cfg) })
	server.POST("/api/login", func(ctx *gin.Context) { handler.Login(ctx, db, &cfg) })

	//需要登录
	Auth := server.Group("/", middleware.Auth(&cfg))
	{
		Auth.GET("/api/user/profile", func(ctx *gin.Context) { handler.GetUserProfile(ctx, db) })
		Auth.PUT("/api/user/profile", func(ctx *gin.Context) { handler.ModUserProfile(ctx, db) })
		Auth.PUT("/api/user/password", func(ctx *gin.Context) { handler.ModUserPassword(ctx, db) })
		Auth.PUT("/api/user/profile/schools", func(ctx *gin.Context) { handler.ModUserSchool(ctx, db) })
		Auth.GET("/api/orders/{order_no}", func(ctx *gin.Context) { handler.GetOrderDetail(ctx, db) })
	}
	//可选登录
	OptionalAuth := server.Group("/", middleware.OptionalAuth(&cfg))
	{
		OptionalAuth.GET("/api/order-categories", func(ctx *gin.Context) { handler.GetOrdercategories(ctx, db) })
		OptionalAuth.GET("/api/schools", func(ctx *gin.Context) { handler.GetSchools(ctx, db) })
		OptionalAuth.GET("/api/runners/{user_id}", func(ctx *gin.Context) { handler.GetRunnerProfile(ctx, db) })
	}
	//需要用户身份登录
	UserAuth := server.Group("/", middleware.RequireRole(model.RoleUser, &cfg, db))
	{
		UserAuth.POST("/api/orders", func(ctx *gin.Context) { handler.PublishOrders(ctx, db) })
		UserAuth.GET("/api/orders/mine/published", func(ctx *gin.Context) { handler.GetMyPublishedOrders(ctx, db) })
	}
	//需要跑者身份登录
	RunnerAuth := server.Group("/", middleware.RequireRole(model.RoleRunner, &cfg, db))
	{
		RunnerAuth.GET("/api/orders/available", func(ctx *gin.Context) { handler.GetAvailableOrders(ctx, db) })
		RunnerAuth.GET("/api/orders/mine/accepted", func(ctx *gin.Context) { handler.GetMyAcceptedOrders(ctx, db) })
	}
	//需要管理员身份登录
	AdminAuth := server.Group("/", middleware.RequireRole(model.RoleAdmin, &cfg, db))
	{
		AdminAuth.POST("/api/admin/order-categories", func(ctx *gin.Context) { handler.AddOrderCategories(ctx, db) })
		AdminAuth.PUT("/api/admin/order-categories/{id}", func(ctx *gin.Context) { handler.ModOrderCategories(ctx, db) })
		AdminAuth.POST("/api/admin/schools", func(ctx *gin.Context) { handler.AddSchool(ctx, db) })
		AdminAuth.PUT("/api/admin/schools/{id}", func(ctx *gin.Context) { handler.ModSchool(ctx, db) })
	}

	if err := server.Run(cfg.Addr()); err != nil {
		log.Fatalf("run server: %v", err)
	}

}
