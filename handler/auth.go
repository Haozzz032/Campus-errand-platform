package handler

import (
	Http "Campus-errand-platform/Http"
	"Campus-errand-platform/config"
	"Campus-errand-platform/middleware"
	"Campus-errand-platform/model"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func getUserID(ctx *gin.Context) (uint64, bool) {
	v, ok := ctx.Get(middleware.CtxUserIDKey)
	if !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
		return 0, false
	}
	userID, ok := v.(uint64)
	if !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
		return 0, false
	}
	return userID, true
}

func Regist(ctx *gin.Context, db *gorm.DB, cfg *config.Config) {
	var req Http.RegistRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.Username = strings.TrimSpace(req.Username)

	data := model.Users{
		Username:     req.Username,
		PasswordHash: req.Password,
		SchoolID:     &req.SchoolID,
		Phone:        req.Phone,
		Status:       model.UserStatusActive,
	}

	switch req.Role {
	case "publisher":
		data.Role = model.RoleUser
	case "runner":
		data.Role = model.RoleRunner
	default:
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "用户注册身份错误"})
		return
	}

	if utf8.RuneCountInString(data.Username) < 3 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "用户名至少3位"})
		return
	}
	if utf8.RuneCountInString(data.Username) > 50 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "用户名不能超过50位"})
		return
	}
	if data.PasswordHash == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "密码不能为空"})
		return
	}
	if len(data.PasswordHash) < 8 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "密码不能小于8位"})
		return
	}
	if len(data.PasswordHash) > 72 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "密码不能超过72位"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(data.PasswordHash), bcrypt.DefaultCost)
	if err != nil {
		log.Println("[regist]hash err:", err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "注册失败"})
		return
	}

	data.PasswordHash = string(hash)

	result := db.Model(&model.Users{}).Create(&data)
	if result.Error != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(result.Error, &mysqlErr) && mysqlErr.Number == 1062 {
			ctx.JSON(http.StatusConflict, gin.H{"error": "用户名重复"})
			return
		}
		log.Println("[regist]db err:", result.Error)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "注册用户失败"})
		return
	}

	tokenStr, err := middleware.SigntToken(data.ID, cfg)
	if err != nil {
		log.Println("[regist]jwt err:", err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "登录失败"})
		return
	}

	res := Http.RegistResponse{
		AccessToken: tokenStr,
		TokenType:   "Bearer",
		ExpiresIn:   uint64(cfg.JWTTTL.Seconds()),
		User:        data,
	}

	ctx.JSON(http.StatusCreated, res)
}

func Login(ctx *gin.Context, db *gorm.DB, cfg *config.Config) {
	var req Http.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "登录请求参数错误"})
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	req.Password = strings.TrimSpace(req.Password)

	if req.Username == "" || req.Password == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "用户名与密码不能为空"})
		return
	}

	var data model.Users
	if err := db.Model(&model.Users{}).Where("username=?", req.Username).First(&data).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
			return
		}
		log.Println("[login]db err:", err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "登录失败"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(data.PasswordHash), []byte(req.Password)); err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
		return
	}

	if data.Status != model.UserStatusActive {
		ctx.JSON(http.StatusConflict, gin.H{"error": "账户已被封禁"})
		return
	}

	tokenStr, err := middleware.SigntToken(data.ID, cfg)
	if err != nil {
		log.Println("[login]jwt err:", err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "登录失败"})
		return
	}

	res := Http.LoginResponse{
		AccessToken: tokenStr,
		TokenType:   "Bearer",
		ExpiresIn:   uint64(cfg.JWTTTL.Seconds()),
		User:        data,
	}
	ctx.JSON(http.StatusOK, res)
}

func ModUserSchool(ctx *gin.Context, db *gorm.DB) {
	var req Http.ModschoolRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	id, ok := getUserID(ctx)
	if !ok {
		return
	}

	result := db.Model(&model.Users{}).Where("id=?", id).Update("school_id", req.SchoolID)
	if result.Error != nil {
		log.Println("[mod_article]db:", result.Error)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "修改学校失败"})
		return
	}

	var data model.Users
	if err := db.Model(&model.Users{}).Where("id=?", id).First(&data).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "未获取到用户信息"})
			return
		}
		log.Println("[ModSchool]db err:", err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户信息失败"})
		return
	}

	res := Http.ModschoolResponse{
		Data: data,
	}
	ctx.JSON(http.StatusOK, res)
}

func GetRunnerProfile(ctx *gin.Context, db *gorm.DB) {
	idstr := ctx.Param("user_id")
	id, err := strconv.ParseUint(idstr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	var data model.RunnerProfiles
	if err := db.Model(&model.RunnerProfiles{}).Where("user_id=?", id).First(&data).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "未获取到跑者信息"})
			return
		}
		log.Println("[ModSchool]db err:", err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "获取跑者信息失败"})
		return
	}

	res := Http.GetRunnerProfileResponse{
		Data: data,
	}
	ctx.JSON(http.StatusOK, res)
}
