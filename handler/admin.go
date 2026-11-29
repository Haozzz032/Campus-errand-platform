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
	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

func AddOrderCategories(ctx *gin.Context, db *gorm.DB) {
	var req Http.AddOrderCategoriesRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	data := model.OrderCategories{
		SchoolID:    req.SchoolID,
		Code:        req.Code,
		Name:        req.Name,
		Description: req.Description,
		IconURL:     req.IconUrl,
		SortOrder:   req.SortOrder,
		IsActive:    req.IsActivite,
	}

	var check_code model.OrderCategories
	codechecker := 0
	_result := db.Model(&model.OrderCategories{}).Where("school_id=? and code=?", data.SchoolID, data.Code).First(&check_code)
	if _result.Error != nil {
		if errors.Is(_result.Error, gorm.ErrRecordNotFound) {
			codechecker = 1
		}
		log.Println("[AddOrderCategories]db err:", _result.Error)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "获取订单分类失败"})
		return
	}

	if codechecker != 1 {
		ctx.JSON(http.StatusConflict, gin.H{"error": "该学校内订单分类code重复"})
		return
	}

	result := db.Model(&model.OrderCategories{}).Create(&data)
	if result.Error != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "添加订单类型失败"})
		return
	}

	res := Http.AddOrderCategoriesResponse{
		Data: data,
	}
	ctx.JSON(http.StatusOK, res)
}

func ModOrderCategories(ctx *gin.Context, db *gorm.DB) {
	var req Http.ModOrderCategoriesRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	idstr := ctx.Param("id")
	id, err := strconv.ParseUint(idstr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的订单分类id"})
		return
	}

	data := model.OrderCategories{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
		IconURL:     req.IconUrl,
		SortOrder:   req.SortOrder,
		IsActive:    req.IsActivite,
	}

	result := db.Model(&model.OrderCategories{}).Where("id=?", id).Select("name,description,icon_url,sort_order,is_active").Updates(&data)
	if result.Error != nil {
		log.Println("[mod_article]db:", result.Error)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "修改订单类型失败"})
		return
	}

	var res_data model.OrderCategories
	if err := db.Model(&model.Schools{}).Where("school_id = ?", id).First(&res_data).Error; err != nil {
		log.Println("[ModOrderCategories]reload err:", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "查询学校订单分类失败"})
		return
	}

	res := Http.ModOrderCategoriesResponse{
		Data: res_data,
	}
	ctx.JSON(http.StatusOK, res)
}

func AddSchool(ctx *gin.Context, db *gorm.DB) {
	var req Http.AddSchoolRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "参数格式错误: " + err.Error()})
		return
	}
	req.Code = strings.TrimSpace(req.Code)
	req.Name = strings.TrimSpace(req.Name)

	if req.Code == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "学校代码不能为空"})
		return
	}
	if len(req.Code) > 32 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "学校代码不能超过32字符"})
		return
	}
	if req.Name == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "学校名称不能为空"})
		return
	}
	if len(req.Name) > 100 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "学校名称不能超过100字符"})
		return
	}

	// status 可选，默认启用
	status := true
	if req.Status != nil {
		status = *req.Status
	}

	data := model.Schools{Code: req.Code, Name: req.Name, Status: status}

	if err := db.Model(&model.Schools{}).Create(&data).Error; err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			ctx.JSON(http.StatusConflict, gin.H{"error": "学校代码重复"})
			return
		}
		log.Println("[AddSchool]db err:", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "新增学校失败"})
		return
	}

	ctx.JSON(http.StatusCreated, Http.AddSchoolResponse{Data: data})
}

func ModSchool(ctx *gin.Context, db *gorm.DB) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的学校id"})
		return
	}

	var req Http.ModSchoolRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "参数格式错误: " + err.Error()})
		return
	}

	var school model.Schools
	if err := db.Model(&model.Schools{}).Where("school_id = ?", id).First(&school).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "学校不存在"})
			return
		}
		log.Println("[ModSchool]db err:", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "查询学校失败"})
		return
	}

	updates := map[string]interface{}{}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" || len(name) > 100 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "学校名称不能为空且不超过100字符"})
			return
		}
		updates["name"] = name
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if len(updates) == 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "没有需要修改的字段"})
		return
	}

	if err := db.Model(&model.Schools{}).Where("school_id = ?", id).Updates(updates).Error; err != nil {
		log.Println("[ModSchool]update err:", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "修改学校失败"})
		return
	}

	if err := db.Model(&model.Schools{}).Where("school_id = ?", id).First(&school).Error; err != nil {
		log.Println("[ModSchool]reload err:", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "查询学校失败"})
		return
	}

	ctx.JSON(http.StatusOK, Http.ModSchoolResponse{Data: school})
}
