package Http

import "Campus-errand-platform/model"

// | 参数 | 类型 | 必填 | 说明 |
// |---|---|---:|---|
// | `school_id` | integer | 是 | 学校 ID |
// | `active_only` | boolean | 否 | 默认 `true`，仅返回启用分类 |
type GetOrdercategoriesRequest struct {
	SchoolID   uint64 `json:"scholl_id"`
	ActiveOnly bool   `json:"active_only"`
}

type GetOrdercategoriesResponse struct {
	Data []model.OrderCategories `json:"data"`
}

type GetSchoolsResponse struct {
	Items    []model.Schools `json:"items"`
	Total    int64           `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}

type AddSchoolRequest struct {
	Code   string `json:"code"`   // 必填，唯一，最多 32 字符
	Name   string `json:"name"`   // 必填，最多 100 字符
	Status *bool  `json:"status"` // 可选，默认 true
}

type AddSchoolResponse struct {
	Data model.Schools `json:"data"`
}

type ModSchoolRequest struct {
	Name   *string `json:"name"`   // 可选
	Status *bool   `json:"status"` // 可选，false=停用
}

type ModSchoolResponse struct {
	Data model.Schools `json:"data"`
}