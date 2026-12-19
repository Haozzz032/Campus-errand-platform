package Http

type GeneralResponse struct {
	Code    int64  `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// | code | HTTP 状态 | 含义 |
// |---:|---:|---|
// | `0` | 200/201 | 成功 |
// | `40001` | 400 | 参数格式或字段校验失败 |
// | `40002` | 400 | 旧密码错误或业务输入错误 |
// | `40101` | 401 | 未携带 JWT |
// | `40102` | 401 | 用户名或密码错误 |
// | `40103` | 401 | JWT 无效或已过期 |
// | `40301` | 403 | 当前角色无权限执行操作 |
// | `40302` | 403 | 账号被封禁或停用 |
// | `40401` | 404 | 学校、用户、订单、付款或举报不存在 |
// | `40901` | 409 | 用户名或学校代码等唯一字段冲突 |
// | `40902` | 409 | 订单已被其他跑者接走 |
// | `40903` | 409 | 重复评价或重复举报 |
// | `42201` | 422 | 当前订单状态不允许该操作 |
// | `42202` | 422 | 用户学校与订单学校不匹配 |
// | `42203` | 422 | 付款金额、付款状态或凭证不合法 |
// | `42901` | 429 | 请求过于频繁 |
// | `50001` | 500 | 服务器内部错误 |

type ErrorCode int64

const (
	CodeSuccess         ErrorCode = 0
	CodeInvalidParam    ErrorCode = 40001
	CodeBusinessInput   ErrorCode = 40002
	CodeMissingToken    ErrorCode = 40101
	CodeBadCredentials  ErrorCode = 40102
	CodeInvalidToken    ErrorCode = 40103
	CodeForbidden       ErrorCode = 40301
	CodeAccountDisabled ErrorCode = 40302
	CodeNotFound        ErrorCode = 40401
	CodeConflict        ErrorCode = 40901
	CodeOrderTaken      ErrorCode = 40902
	CodeDuplicateAction ErrorCode = 40903
	CodeInvalidState    ErrorCode = 42201
	CodeSchoolMismatch  ErrorCode = 42202
	CodeInvalidPayment  ErrorCode = 42203
	CodeTooManyRequests ErrorCode = 42901
	CodeInternalError   ErrorCode = 50001
)

func SuccessResponse(data any) GeneralResponse {
	return GeneralResponse{
		Code:    int64(CodeSuccess),
		Message: "ok",
		Data:    data,
	}
}

func FailResponse(code ErrorCode, message string) GeneralResponse {
	return GeneralResponse{
		Code:    int64(code),
		Message: message,
		Data:    nil,
	}
}

// 错误码到 HTTP 状态码
func ErrorHTTPStatus(code ErrorCode) int {
	switch code {
	case CodeInvalidParam, CodeBusinessInput:
		return 400
	case CodeMissingToken, CodeBadCredentials, CodeInvalidToken:
		return 401
	case CodeForbidden, CodeAccountDisabled:
		return 403
	case CodeNotFound:
		return 404
	case CodeConflict, CodeOrderTaken, CodeDuplicateAction:
		return 409
	case CodeInvalidState, CodeSchoolMismatch, CodeInvalidPayment:
		return 422
	case CodeTooManyRequests:
		return 429
	default:
		return 500
	}
}
