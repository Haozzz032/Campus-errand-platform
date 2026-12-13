package handler

import (
	Http "Campus-errand-platform/Http"
	"Campus-errand-platform/model"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetAvailableOrders(ctx *gin.Context, db *gorm.DB) {
	id, ok := getUserID(ctx) 
	if !ok {
		return
	}

	var runner model.Users
	if err := db.Model(&model.Users{}).Where("id=?", id).First(&runner).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
			return
		}
		log.Println("[GetAvailableOrders]db err:", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "查询用户失败"})
		return
	}
	if runner.SchoolID == nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "您尚未绑定学校"})
		return
	}
	schoolID := *runner.SchoolID // 解饮用

	// 2. 分页参数
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	// 3. 可接订单 = 已发布(published) + 还没人接(runner_id IS NULL) + 本校
	query := db.Model(&model.Orders{}).
		Where("status = ? AND runner_id IS NULL AND school_id = ?", model.OrderStatusPublished, schoolID)

	if cidStr := ctx.Query("category_id"); cidStr != "" {
		if cid, err := strconv.ParseUint(cidStr, 10, 64); err == nil && cid > 0 {
			query = query.Where("category_id = ?", cid)
		}
	}

	// 关键字检索
	if keyword := strings.TrimSpace(ctx.Query("keyword")); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("title LIKE ? OR description LIKE ?", like, like)
	}

	// 排序
	switch ctx.Query("sort") {
	case "reward_desc":
		query = query.Order("remuneration_cents DESC")
	case "deadline_asc":
		query = query.Order("deadline ASC")
	default: // newest
		query = query.Order("created_at DESC")
	}

	// 7. 总数 + 当前页（Preload 出分类和发布者；可接订单没有 runner，不用 Preload Runner）
	var total int64
	if err := query.Count(&total).Error; err != nil {
		log.Println("[GetAvailableOrders]count err:", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "查询订单失败"})
		return
	}

	var orders []model.Orders
	if err := query.Preload("Category").Preload("Publisher").
		Limit(pageSize).Offset((page - 1) * pageSize).
		Find(&orders).Error; err != nil {
		log.Println("[GetAvailableOrders]db err:", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "查询订单失败"})
		return
	}

	// 8. 组装 DTO
	items := make([]Http.OrderSummary, 0, len(orders))
	for _, o := range orders {
		items = append(items, Http.ToOrderSummary(o))
	}

	ctx.JSON(http.StatusOK, Http.OrderSummaryPage{
		Items: items, Total: total, Page: page, PageSize: pageSize,
	})
}

func GetMyAcceptedOrders(ctx *gin.Context, db *gorm.DB) {
	id, ok := getUserID(ctx)
	if !ok {
		return
	}

	// 分页
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	// 我接取的订单 = runner_id = 当前用户
	query := db.Model(&model.Orders{}).Where("runner_id = ?", id)

	if statusStr := strings.TrimSpace(ctx.Query("status")); statusStr != "" {
		s, valid := Http.OrderStatusFromString(statusStr)
		if !valid {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的订单状态"})
			return
		}
		query = query.Where("status = ?", s)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		log.Println("[GetMyAcceptedOrders]count err:", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "查询订单失败"})
		return
	}

	var orders []model.Orders
	if err := query.Preload("Category").Preload("Publisher").Preload("Runner").
		Order("created_at DESC"). // 按接单时间或创建时间倒序
		Limit(pageSize).Offset((page - 1) * pageSize).
		Find(&orders).Error; err != nil {
		log.Println("[GetMyAcceptedOrders]db err:", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "查询订单失败"})
		return
	}

	items := make([]Http.OrderSummary, 0, len(orders))
	for _, o := range orders {
		items = append(items, Http.ToOrderSummary(o))
	}

	ctx.JSON(http.StatusOK, Http.OrderSummaryPage{
		Items: items, Total: total, Page: page, PageSize: pageSize,
	})
}