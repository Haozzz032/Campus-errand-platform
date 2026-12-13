package Http

import ("Campus-errand-platform/model"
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

//分页返回
type OrderSummaryPage struct {
	Items    []OrderSummary `json:"items"`
	Total    int64          `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
}