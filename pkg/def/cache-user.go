package def

import "time"

type User struct {
	ID          int32      `json:"id"`
	TenantID    int32      `json:"tenantId"` // 宿主 ID
	Openid      *string    `json:"openid"`
	Unionid     *string    `json:"unionid"`
	Username    string     `json:"username"`
	Status      int16      `json:"status"`
	LastLoginAt *time.Time `json:"lastLoginAt"`
	Permission  []string
}
