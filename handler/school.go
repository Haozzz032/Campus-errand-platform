package handler

import (
	"Campus-errand-platform/Http"
	"Campus-errand-platform/model"
	"errors"
	"log"
	"net/http"

	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetOrdercategories(ctx *gin.Context, db *gorm.DB) {
	var req Http.GetOrdercategoriesRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var data []model.OrderCategories
	result := db.Model(&model.OrderCategories{}).Where("school_id=? and IsActive=?", req.SchoolID, req.ActiveOnly).Order("sort_order ASC").Find(&data)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusConflict, gin.H{"error": "当前学校暂无开放订单类型"})
			return
		}
		log.Println("[GetOrdercategories]db err:", result.Error)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "查询订单类型失败"})
		return
	}

	res := Http.GetOrdercategoriesResponse{
		Data: data,
	}

	ctx.JSON(http.StatusOK, res)
}

func GetSchools(ctx *gin.Context, db *gorm.DB) {
	// 分页参数，带默认值和上限保护
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 { // api.md：分页上限固定 100
		pageSize = 100
	}
	keyword := strings.TrimSpace(ctx.Query("keyword"))

	// 只返回启用的学校
	query := db.Model(&model.Schools{}).Where("status = ?", true)
	if keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("name LIKE ? OR code LIKE ?", like, like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		log.Println("[GetSchools]count err:", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "查询学校失败"})
		return
	}

	var data []model.Schools
	if err := query.Order("school_id ASC").
		Limit(pageSize).Offset((page - 1) * pageSize).
		Find(&data).Error; err != nil {
		log.Println("[GetSchools]db err:", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "查询学校失败"})
		return
	}

	ctx.JSON(http.StatusOK, Http.GetSchoolsResponse{
		Items:    data,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}
