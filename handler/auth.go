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
		Data: Http.ToUserSelf(data),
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

func GetUserProfile(ctx *gin.Context, db *gorm.DB) {
	id, ok := getUserID(ctx)
	if !ok {
		return
	}

	var data model.Users
	if err := db.Model(&model.Users{}).Where("id=?", id).First(&data).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
			return
		}
		log.Println("[GetUserProfile]db err:", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户资料失败"})
		return
	}

	ctx.JSON(http.StatusOK, Http.GetUserProfileResponse{Data: Http.ToUserSelf(data)})
}

func ModUserProfile(ctx *gin.Context, db *gorm.DB) {
	id, ok := getUserID(ctx)
	if !ok {
		return
	}

	var req Http.ModUserProfileRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "参数格式错误: " + err.Error()})
		return
	}

	// 只更新调用方传了的字段
	updates := map[string]interface{}{}

	if req.Username != nil {
		name := strings.TrimSpace(*req.Username)
		if n := utf8.RuneCountInString(name); n < 3 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "用户名至少3位"})
			return
		} else if n > 50 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "用户名不能超过50位"})
			return
		}
		updates["username"] = name
	}
	if req.Phone != nil {
		phone := strings.TrimSpace(*req.Phone)
		if phone == "" {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "手机号不能为空"})
			return
		}
		updates["phone"] = phone
	}

	if len(updates) == 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "没有需要修改的字段"})
		return
	}

	if err := db.Model(&model.Users{}).Where("id=?", id).Updates(updates).Error; err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			ctx.JSON(http.StatusConflict, gin.H{"error": "用户名已被占用"})
			return
		}
		log.Println("[ModUserProfile]db err:", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "修改资料失败"})
		return
	}

	var data model.Users
	if err := db.Model(&model.Users{}).Where("id=?", id).First(&data).Error; err != nil {
		log.Println("[ModUserProfile]reload err:", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户资料失败"})
		return
	}

	ctx.JSON(http.StatusOK, Http.ModUserProfileResponse{Data: Http.ToUserSelf(data)})
}

func ModUserPassword(ctx *gin.Context, db *gorm.DB) {
	id, ok := getUserID(ctx)
	if !ok {
		return
	}

	var req Http.ModUserPasswordRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "参数格式错误: " + err.Error()})
		return
	}

	if req.NewPassword == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "新密码不能为空"})
		return
	}
	if len(req.NewPassword) < 8 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "新密码不能小于8位"})
		return
	}
	if len(req.NewPassword) > 72 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "新密码不能超过72位"})
		return
	}

	var data model.Users
	if err := db.Model(&model.Users{}).Where("id=?", id).First(&data).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
			return
		}
		log.Println("[ModUserPassword]db err:", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户失败"})
		return
	}

	if data.Status == model.UserStatusBanned {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "用户已被封禁"})
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(data.PasswordHash), []byte(req.OldPassword)); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "旧密码错误"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Println("[ModUserPassword]hash err:", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "修改密码失败"})
		return
	}

	if err := db.Model(&model.Users{}).Where("id=?", id).
		Update("password_hash", string(hash)).Error; err != nil {
		log.Println("[ModUserPassword]db err:", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "修改密码失败"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": nil})
}
