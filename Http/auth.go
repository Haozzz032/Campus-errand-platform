package Http

import (
	"Campus-errand-platform/model"
	"time"
)

// | 参数 | 类型 | 必填 | 说明 |
// |---|---|---:|---|
// | `username` | string | 是 | 3-50 个字符，全平台唯一 |
// | `password` | string | 是 | 8-72 个字符，服务端只保存哈希 |
// | `role` | string | 是 | `publisher` 或 `runner` |
// | `school_id` | integer | 是 | 已启用的学校 ID |
// | `phone` | string | 是 | 手机号，用于订单联系 |
type RegistRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Role     string `json:"role"`
	SchoolID uint64 `json:"school_id"`
	Phone    string `json:"phone"`
}

// | 参数 | 类型 | 必填 | 说明 |
// |---|---|---:|---|
// | `username` | string | 是 | 用户名 |
// | `password` | string | 是 | 明文密码，仅用于校验 |
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// ```json
//
//	{
//	  "access_token": "<jwt>",
//	  "token_type": "Bearer",
//	  "expires_in": 604800,
//	  "user": {}
//	}
//
// ```
type RegistResponse struct {
	AccessToken string      `json:"access_token"`
	TokenType   string      `json:"token_type"`
	ExpiresIn   uint64      `json:"expires_in"`
	User        model.Users `json:"user"`
}

type LoginResponse struct {
	AccessToken string      `json:"access_token"`
	TokenType   string      `json:"token_type"`
	ExpiresIn   uint64      `json:"expires_in"`
	User        model.Users `json:"user"`
}

// | 参数 | 类型 | 必填 | 说明 |
// |---|---|---:|---|
// | `school_id` | integer | 否 | 已启用的学校id |
type ModschoolRequest struct {
	SchoolID uint64 `json:"school_id"`
}

type ModschoolResponse struct {
	Data model.Users `json:"data"`
}

type GetRunnerProfileResponse struct {
	Data model.RunnerProfiles `json:"data"`
}

type GetUserProfileResponse struct {
	Data UserSelf `json:"data"`
}

type UserSelf struct {
	ID             uint64     `json:"id"`
	Username       string     `json:"username"`
	Role           string     `json:"role"`          // publisher / runner / auth
	SchoolID       *uint64    `json:"school_id"`
	Phone          string     `json:"phone"`
	Status         string     `json:"status"`        // active / banned / disabled
	BanReason      string     `json:"ban_reason"`
	BannedUntil    *time.Time `json:"banned_until"`
	ViolationTimes uint64     `json:"violation_times"`
	CreatedAt      time.Time  `json:"created_at"`
}

// ToUserSelf 把 model.Users 转成 UserSelf
func ToUserSelf(u model.Users) UserSelf {
	return UserSelf{
		ID:             u.ID,
		Username:       u.Username,
		Role:           roleToString(u.Role),
		SchoolID:       u.SchoolID,
		Phone:          u.Phone,
		Status:         statusToString(u.Status),
		BanReason:      u.BanReason,
		BannedUntil:    u.BannedUntil,
		ViolationTimes: u.ViolationTimes,
		CreatedAt:      u.CreatedAt,
	}
}

func roleToString(r model.Role) string {
	switch r {
	case model.RoleRunner:
		return "runner"
	case model.RoleAdmin:
		return "auth"
	default:
		return "publisher"
	}
}

func statusToString(s model.UserStatus) string {
	switch s {
	case model.UserStatusBanned:
		return "banned"
	case model.UserStatusDisabled:
		return "disabled" 
	default:
		return "active"
	}
}

// ModUserPasswordRequest 修改密码请求
type ModUserPasswordRequest struct {
	OldPassword string `json:"old_password"` // 必填，当前密码
	NewPassword string `json:"new_password"` // 必填，8-72 字符
}

type ModUserProfileRequest struct {
	Username *string `json:"username"` // 可选，修改后ye唯一
	Phone    *string `json:"phone"`    // 可选
}
type ModUserProfileResponse struct {
	Data UserSelf `json:"data"`
}
