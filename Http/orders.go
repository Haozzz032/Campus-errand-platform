package Http

import (
	"Campus-errand-platform/model"
	"time"
)

type CategoryRef struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}

type UserRef struct {
	ID       uint64 `json:"id"`
	Username string `json:"username"`
}

type OrderSummary struct {
	OrderNo           string      `json:"order_no"`
	SchoolID          uint64      `json:"school_id"`
	Category          CategoryRef `json:"category"`
	Title             string      `json:"title"`
	Publisher         UserRef     `json:"publisher"`
	Runner            *UserRef    `json:"runner"`
	RemunerationCents int64       `json:"remuneration_cents"`
	StartPlace        string      `json:"start_place"`
	EndPlace          string      `json:"end_place"`
	Status            string      `json:"status"`
	Deadline          time.Time   `json:"deadline"`
	CreatedAt         time.Time   `json:"created_at"`
}

func ToOrderSummary(o model.Orders) OrderSummary {
	s := OrderSummary{
		OrderNo:           o.OrderNo,
		SchoolID:          o.SchoolID,
		Category:          CategoryRef{ID: o.Category.ID, Name: o.Category.Name},
		Title:             o.Title,
		Publisher:         UserRef{ID: o.Publisher.ID, Username: o.Publisher.Username},
		RemunerationCents: o.RemunerationCents,
		StartPlace:        o.StartPlace,
		EndPlace:          o.EndPlace,
		Status:            orderStatusToString(o.Status),
		Deadline:          o.Deadline,
		CreatedAt:         o.CreatedAt,
	}
	if o.Runner != nil {
		s.Runner = &UserRef{ID: o.Runner.ID, Username: o.Runner.Username}
	}
	return s
}

func orderStatusToString(s model.OrderStatus) string {
	switch s {
	case model.OrderStatusAccepted:
		return "accepted"
	case model.OrderStatusDelivering:
		return "delivering"
	case model.OrderStatusArrived:
		return "arrived"
	case model.OrderStatusConfirmed:
		return "confirmed"
	case model.OrderStatusCanceled:
		return "canceled"
	default:
		return "published"
	}
}

func OrderStatusFromString(s string) (model.OrderStatus, bool) {
	switch s {
	case "published":
		return model.OrderStatusPublished, true
	case "accepted":
		return model.OrderStatusAccepted, true
	case "delivering":
		return model.OrderStatusDelivering, true
	case "arrived":
		return model.OrderStatusArrived, true
	case "confirmed":
		return model.OrderStatusConfirmed, true
	case "canceled":
		return model.OrderStatusCanceled, true
	default:
		return 0, false
	}
}

// 分页返回
type OrderSummaryPage struct {
	Items    []OrderSummary `json:"items"`
	Total    int64          `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
}

// | 参数 | 类型 | 必填 | 说明 |
// |---|---|---:|---|
// | `category_id` | integer | 是 | 与发布者同校且启用的分类 |
// | `title` | string | 是 | 1-100 个字符 |
// | `description` | string | 是 | 订单详细说明 |
// | `remuneration_cents` | integer | 是 | 固定报酬，单位分，不能小于 0 |
// | `start_place` | string | 是 | 取件地点 |
// | `end_place` | string | 是 | 送达地点 |
// | `contact_name` | string | 是 | 订单联系人 |
// | `user_phone` | string | 是 | 本次订单联系电话 |
// | `deadline` | string | 是 | RFC3339 时间，必须晚于当前时间 |
type PublishOrderRequest struct {
	CategoryID        uint64 `json:"category_id"`
	Title             string `json:"title"`
	Description       string `json:"description"`
	RemunerationCents int64  `json:"remuneration_cents"`
	StartPlace        string `json:"start_place"`
	EndPlace          string `json:"end_place"`
	ContactName       string `json:"contact_name"`
	UserPhone         string `json:"user_phone"`
	Deadline          string `json:"deadline"`
}

type OrderDetail struct {
	OrderSummary
	Description      string     `json:"description"`
	ContactName      string     `json:"contact_name"`
	UserPhone        string     `json:"user_phone"`
	AcceptTime       *time.Time `json:"accept_time"`
	RunnerFinishedAt *time.Time `json:"runner_finished_at"`
	AutoConfirmAt    *time.Time `json:"auto_confirm_at"`
	ConfirmedAt      *time.Time `json:"confirmed_at"`
	CanceledByID     *uint64    `json:"canceled_by_id"`
	CanceledByRole   *string    `json:"canceled_by_role"`
	CanceledAt       *time.Time `json:"canceled_at"`
	CancelReason     string     `json:"cancel_reason"`
	AllowedActions   []string   `json:"allowed_actions"`
	Payment          *Payment   `json:"payment"`
}

type RedactedOrderDetail struct {
	OrderSummary
	Description    string   `json:"description"`
	AllowedActions []string `json:"allowed_actions"`
}

func ToRoleString(role model.Role) string {
	switch role {
	case model.RoleAdmin:
		return "admin"
	case model.RoleUser:
		return "publisher"
	case model.RoleRunner:
		return "runner"
	}
	return ""
}

type PaymentProof struct {
	ID           uint64  `json:"id"`
	FileURL      string  `json:"file_url"`
	UploadedByID *uint64 `json:"uploaded_by_id"`
}

type Payment struct {
	OrderNo       string         `json:"order_no"`
	AmountCents   int64          `json:"amount_cents"`
	Method        *string        `json:"method"`
	Status        string         `json:"status"`
	ReportedByID  *uint64        `json:"reported_by_id"`
	ReportedAt    *time.Time     `json:"reported_at"`
	ConfirmedByID *uint64        `json:"confirmed_by_id"`
	ConfirmedAt   *time.Time     `json:"confirmed_at"`
	Note          string         `json:"note"`
	Proofs        []PaymentProof `json:"proofs,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

func paymentMethodToString(m *model.PaymentMethod) *string {
	if m == nil {
		return nil
	}

	var s string
	switch *m {
	case model.PaymentMethodWeChat:
		s = "wechat"
	case model.PaymentMethodAlipay:
		s = "alipay"
	case model.PaymentMethodCash:
		s = "cash"
	case model.PaymentMethodOther:
		s = "other"
	default:
		s = "unknown"
	}
	return &s
}

func paymentStatusToString(s model.PaymentStatus) string {
	switch s {
	case model.PaymentStatusPending:
		return "pending"
	case model.PaymentStatusReported:
		return "reported"
	case model.PaymentStatusConfirmed:
		return "confirmed"
	case model.PaymentStatusDisputed:
		return "disputed"
	case model.PaymentStatusRefunded:
		return "refunded"
	case model.PaymentStatusCanceled:
		return "canceled"
	default:
		return ""
	}
}

func ToPayment(orderNo string, p *model.OrderPayments) *Payment {
	if p == nil {
		return nil
	}

	return &Payment{
		OrderNo:       orderNo,
		AmountCents:   p.AmountCents,
		Method:        paymentMethodToString(p.Method),
		Status:        paymentStatusToString(p.Status),
		ReportedByID:  p.ReportedByID,
		ReportedAt:    p.ReportedAt,
		ConfirmedByID: p.ConfirmedByID,
		ConfirmedAt:   p.ConfirmedAt,
		Note:          p.Note,
		CreatedAt:     p.CreatedAt,
		UpdatedAt:     p.UpdatedAt,
	}
}
