package handler

import (
	Http "Campus-errand-platform/Http"
	"Campus-errand-platform/middleware"
	"Campus-errand-platform/model"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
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
	schoolID := *runner.SchoolID // 解引用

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

func PublishOrders(ctx *gin.Context, db *gorm.DB) {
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
	schoolID := *runner.SchoolID // 解引用

	var req Http.PublishOrderRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "请求错误"})
		return
	}

	var OrderCategory []model.OrderCategories
	result := db.Model(&model.OrderCategories{}).Where("id=? and school_id=? and IsActive=?", req.CategoryID, schoolID, true).Order("sort_order ASC").Find(&OrderCategory)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusConflict, gin.H{"error": "当前学校暂无开放当前订单类型"})
			return
		}
		log.Println("[GetOrdercategories]db err:", result.Error)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "查询订单类型失败"})
		return
	}

	if utf8.RuneCountInString(req.Title) < 1 || utf8.RuneCountInString(req.Title) > 100 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "订单名长度必须在1-100之间"})
		return
	}

	if utf8.RuneCountInString(req.Description) < 1 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "订单描述不得为空"})
		return
	}

	if req.RemunerationCents < 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "订单固定报酬不得小于0"})
		return
	}

	if req.StartPlace == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "订单开始位置不得为空"})
		return
	}

	if req.EndPlace == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "订单开始位置不得为空"})
		return
	}

	if req.ContactName == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "订单联系人名不得为空"})
		return
	}

	if req.UserPhone == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "订单联系人电话不得为空"})
		return
	}
	if req.Deadline == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "订单截至时间不得为空"})
		return
	}

	// RFC3339 格式解析
	t, err := time.Parse(time.RFC3339, req.Deadline)
	if err != nil {
		// 格式不合法
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "订单截至时间不合法"})
		return
	}
	if t.Before(time.Now()) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "订单截至时间需要晚于当前时间"})
		return
	}

	data := model.Orders{
		SchoolID:          schoolID,
		CategoryID:        req.CategoryID,
		Title:             req.Title,
		Description:       req.Description,
		PublisherID:       id,
		RemunerationCents: req.RemunerationCents,
		StartPlace:        req.StartPlace,
		EndPlace:          req.EndPlace,
		ContactName:       req.ContactName,
		UserPhone:         req.UserPhone,
		Status:            model.OrderStatusPublished,
		Deadline:          t,
	}

	orderlog := model.OrderStatusLogs{
		OrderID:      data.ID,
		ToStatus:     model.OrderStatusPublished,
		OperatorType: model.ActorTypePublisher,
		OperatorID:   &id,
		Reason:       "[system]publish order",
	}

	var ReTryTime = 0

	_result := db.Transaction(func(tx *gorm.DB) error {
		for ReTryTime = 0; ReTryTime < middleware.OrderNoMaxRetryTime; ReTryTime++ {
			data.OrderNo = middleware.NewOrderNo()
			if err := db.Model(&model.Orders{}).Create(&data).Error; err != nil {
				var mysqlErr *mysql.MySQLError
				if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
					continue
				}
				log.Println("[PublishOrders]db err:", result.Error)
				return err
			} else {
				if err := db.Model(&model.OrderStatusLogs{}).Create(&orderlog).Error; err != nil {
					var mysqlErr *mysql.MySQLError
					if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
						return err
					}
					log.Println("[PublishOrders]db err:", result.Error)
					return err
				}
			}
			break
		}
		return nil
	})

	if _result != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "发布失败"})
		return
	}

	if ReTryTime >= middleware.OrderNoMaxRetryTime {
		log.Println("[publish]OrderNo err:", "生成订单号重试次数过多")
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "发布失败，请重试"})
		return
	}

	ctx.JSON(http.StatusCreated, Http.ToOrderSummary(data))
}

func GetMyPublishedOrders(ctx *gin.Context, db *gorm.DB) {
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

	// 我发布的订单 = publisher_id = 当前用户
	query := db.Model(&model.Orders{}).Where("publisher_id = ?", id)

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
		log.Println("[GetMyPublishedOrders]count err:", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "查询订单失败"})
		return
	}

	var orders []model.Orders
	if err := query.Preload("Category").Preload("Publisher").Preload("Runner").
		Order("created_at DESC"). // 按接单时间或创建时间倒序
		Limit(pageSize).Offset((page - 1) * pageSize).
		Find(&orders).Error; err != nil {
		log.Println("[GetMyPublishedOrders]db err:", err)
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

func GetOrderDetail(ctx *gin.Context, db *gorm.DB) {
	order_no := ctx.Param("order_no")
	if order_no == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "请求订单号为空"})
		return
	}

	id, ok := getUserID(ctx)
	if !ok {
		return
	}

	var user model.Users
	if err := db.Model(&model.Users{}).Where("id=?", id).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
			return
		}
		log.Println("[GetOrderDetail]db err:", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "查询用户失败"})
		return
	}
	if user.Role != model.RoleAdmin && user.SchoolID == nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "您尚未绑定学校"})
		return
	}
	if user.Status != model.UserStatusActive {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "账号异常"})
		return
	}

	var order model.Orders
	if err := db.Model(&model.Orders{}).Preload("Category").
		Preload("Publisher").
		Preload("Runner").
		Where("order_no=?", order_no).
		First(&order).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "订单不存在"})
			return
		}
		log.Println("[GetOrderDetail]db err:", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "查询订单失败"})
		return
	}
	var paymentptr *model.OrderPayments = nil
	var payment model.OrderPayments
	if err := db.Model(&model.OrderPayments{}).Where("order_id=?", order.ID).First(&payment).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Println("[GetOrderDetail]db err:", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "查询订单失败"})
			return
		}
	} else {
		paymentptr = &payment
	}
	var rolestr *string = nil
	if order.CanceledByRole != nil {
		s := Http.ToRoleString(*order.CanceledByRole)
		rolestr = &s
	}

	if user.Role == model.RoleAdmin {
		//管理员
		actions := []string{"report", "view_logs"}
		if order.Status != model.OrderStatusConfirmed && order.Status != model.OrderStatusCanceled {
			actions = append(actions, "cancel")
		}
		res := Http.OrderDetail{
			OrderSummary:     Http.ToOrderSummary(order),
			Description:      order.Description,
			ContactName:      order.ContactName,
			UserPhone:        order.UserPhone,
			AcceptTime:       order.AcceptTime,
			RunnerFinishedAt: order.RunnerFinishedAt,
			AutoConfirmAt:    order.AutoConfirmAt,
			ConfirmedAt:      order.ConfirmedAt,
			CanceledByID:     order.CanceledByID,
			CanceledByRole:   rolestr,
			CanceledAt:       order.CanceledAt,
			CancelReason:     order.CancelReason,
			AllowedActions:   actions,
			Payment:          Http.ToPayment(order.OrderNo, paymentptr),
		}
		ctx.JSON(http.StatusOK, gin.H{"data": res})
		return

	} else if user.ID == order.PublisherID {
		//发布者
		actions := []string{}
		if order.Status == model.OrderStatusPublished {
			actions = []string{"cancel", "view_logs", "report"}
		}
		if order.Status == model.OrderStatusAccepted || order.Status == model.OrderStatusDelivering {
			actions = append(actions, "cancel", "view_logs", "report")
			if paymentptr == nil {
				actions = append(actions, "report_payment")
			} else if payment.Status == model.PaymentStatusPending || payment.Status == model.PaymentStatusReported {
				actions = append(actions, "report_payment")
			}
		}
		if order.Status == model.OrderStatusArrived {
			actions = append(actions, "cancel", "view_logs", "report", "confirm")
			if paymentptr == nil {
				actions = append(actions, "report_payment")
			} else if payment.Status == model.PaymentStatusPending || payment.Status == model.PaymentStatusReported {
				actions = append(actions, "report_payment")
			}
		}
		if order.Status == model.OrderStatusConfirmed {
			actions = append(actions, "report", "view_logs")
			if paymentptr == nil {
				actions = append(actions, "report_payment")
			} else if payment.Status == model.PaymentStatusPending || payment.Status == model.PaymentStatusReported {
				actions = append(actions, "report_payment")
			}
			var rate model.RunnerRatings
			if err := db.Model(&model.RunnerRatings{}).Where("order_id=? and user_id=?", order.ID, user.ID).First(&rate).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					actions = append(actions, "rate")
				} else {
					log.Println("[GetOrderDetail]db err:", err)
					ctx.JSON(http.StatusInternalServerError, gin.H{"error": "查询订单评价信息失败"})
					return
				}
			}
		}
		if order.Status == model.OrderStatusCanceled {
			actions = append(actions, "view_logs", "report")
		}
		res := Http.OrderDetail{
			OrderSummary:     Http.ToOrderSummary(order),
			Description:      order.Description,
			ContactName:      order.ContactName,
			UserPhone:        order.UserPhone,
			AcceptTime:       order.AcceptTime,
			RunnerFinishedAt: order.RunnerFinishedAt,
			AutoConfirmAt:    order.AutoConfirmAt,
			ConfirmedAt:      order.ConfirmedAt,
			CanceledByID:     order.CanceledByID,
			CanceledByRole:   rolestr,
			CanceledAt:       order.CanceledAt,
			CancelReason:     order.CancelReason,
			AllowedActions:   actions,
			Payment:          Http.ToPayment(order.OrderNo, paymentptr),
		}
		ctx.JSON(http.StatusOK, gin.H{"data": res})
		return
	} else if order.RunnerID != nil && user.ID == *order.RunnerID {
		//接单跑者
		actions := []string{}
		if order.Status == model.OrderStatusAccepted {
			actions = []string{"start_delivery", "cancel", "view_logs", "report"}
		}
		if order.Status == model.OrderStatusDelivering {
			actions = append(actions, "arrive", "cancel", "view_logs", "report")
		}
		if order.Status == model.OrderStatusArrived {
			actions = append(actions, "cancel", "view_logs", "report")
		}
		if order.Status == model.OrderStatusConfirmed {
			actions = append(actions, "report", "view_logs")
			var rate model.UserRatings
			if err := db.Model(&model.UserRatings{}).Where("order_id=? and runner_id=?", order.ID, user.ID).First(&rate).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					actions = append(actions, "rate")
				} else {
					log.Println("[GetOrderDetail]db err:", err)
					ctx.JSON(http.StatusInternalServerError, gin.H{"error": "查询订单评价信息失败"})
					return
				}
			}
		}
		if paymentptr != nil && payment.Status == model.PaymentStatusReported && order.Status != model.OrderStatusCanceled {
			actions = append(actions, "confirm_payment")
		}
		if order.Status == model.OrderStatusCanceled {
			actions = append(actions, "view_logs", "report")
		}
		res := Http.OrderDetail{
			OrderSummary:     Http.ToOrderSummary(order),
			Description:      order.Description,
			ContactName:      order.ContactName,
			UserPhone:        order.UserPhone,
			AcceptTime:       order.AcceptTime,
			RunnerFinishedAt: order.RunnerFinishedAt,
			AutoConfirmAt:    order.AutoConfirmAt,
			ConfirmedAt:      order.ConfirmedAt,
			CanceledByID:     order.CanceledByID,
			CanceledByRole:   rolestr,
			CanceledAt:       order.CanceledAt,
			CancelReason:     order.CancelReason,
			AllowedActions:   actions,
			Payment:          Http.ToPayment(order.OrderNo, paymentptr),
		}
		ctx.JSON(http.StatusOK, gin.H{"data": res})
		return
	} else if user.Role == model.RoleUser {
		//未参与用户
		if order.Status != model.OrderStatusPublished || order.RunnerID != nil || *user.SchoolID != order.SchoolID {
			ctx.JSON(http.StatusForbidden, gin.H{"error": "无权限查看该订单"})
			return
		}
		res := Http.RedactedOrderDetail{
			OrderSummary:   Http.ToOrderSummary(order),
			Description:    order.Description,
			AllowedActions: []string{},
		}
		ctx.JSON(http.StatusOK, gin.H{"data": res})
		return
	} else if user.Role == model.RoleRunner {
		//未参与跑者
		if order.Status != model.OrderStatusPublished || order.RunnerID != nil || *user.SchoolID != order.SchoolID {
			ctx.JSON(http.StatusForbidden, gin.H{"error": "无权限查看该订单"})
			return
		}
		actions := []string{}
		if order.Status == model.OrderStatusPublished {
			actions = append(actions, "accept")
		}
		res := Http.RedactedOrderDetail{
			OrderSummary:   Http.ToOrderSummary(order),
			Description:    order.Description,
			AllowedActions: actions,
		}
		ctx.JSON(http.StatusOK, gin.H{"data": res})
		return
	}
}
