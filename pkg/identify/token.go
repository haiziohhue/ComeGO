package identify

import (
	"ComeGO/pkg/config"
	"ComeGO/pkg/errs"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims 包含标准声明和自定义声明
type Claims struct {
	SessionID    string `json:"session_id,omitempty"`
	LoginUserKey string `json:"login_user_key,omitempty"`
	jwt.RegisteredClaims
}
type JwtHandler interface {
	CreateToken(SessionID string) (string, error)
	ParseToken(token string) (*Claims, error)
	// IsInvalid 无效
	IsInvalid(token string) error
	// invalidSecret 无效密钥
	invalidSecret(token string) bool
	// invalidExpire 过期
	invalidExpire(token string) bool
}
type JWTClient struct {
	Secret []byte
	Issuer string
	Expire int64
	JwtHandler
}

var JWT JWTClient

func NewJwt(conf *config.Config) JwtHandler {
	jwtConf := conf.JWT
	Expire := int64(0)
	if jwtConf.Expire != "" {
		duration, err := time.ParseDuration(jwtConf.Expire)
		if err != nil {
			panic(err)
		}
		Expire = int64(duration.Seconds())
	}
	Secret := ""
	if jwtConf.Secret != "" {
		Secret = jwtConf.Secret
	}
	Issuer := "blank"
	if jwtConf.Issuer != "" {
		Issuer = jwtConf.Issuer
	}
	decodeSecret, err := base64.StdEncoding.DecodeString(Secret)
	if err != nil {
		panic(err)
	}
	JWT = JWTClient{
		Secret: decodeSecret,
		Issuer: Issuer,
		Expire: Expire,
	}
	return JWT
}

func (h JWTClient) CreateToken(sessionID string) (string, error) {
	claims := Claims{
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    h.Issuer,                                                                  // 发行人
			IssuedAt:  jwt.NewNumericDate(time.Now()),                                            // 签发时间
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Second * time.Duration(h.Expire))), // 过期时间
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(h.Secret)
}

func (h JWTClient) CreateTokenWithIssuer(sessionID string, issuer string) (string, error) {
	claims := Claims{
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,                                                                    // 发行人
			IssuedAt:  jwt.NewNumericDate(time.Now()),                                            // 签发时间
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Second * time.Duration(h.Expire))), // 过期时间
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(h.Secret)
}
func (h JWTClient) CreateToken180D(sessionID string, issuer string) (string, error) {
	claims := Claims{
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,                                                                // 发行人
			IssuedAt:  jwt.NewNumericDate(time.Now()),                                        // 签发时间
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * time.Duration(180*24))), // 过期时间
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(h.Secret)
}
func (h JWTClient) ParseToken(tokenString string) (*Claims, error) {
	tokenString, _ = strings.CutPrefix(tokenString, "Bearer ")
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return h.Secret, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

func (h JWTClient) IsInvalid(tokenString string) error {
	tokenString, _ = strings.CutPrefix(tokenString, "Bearer ")
	if h.invalidSecret(tokenString) {
		return errs.New(errs.TokenInvalid)
	}
	if h.invalidExpire(tokenString) {
		return errs.New(errs.TokenExpired)
	}
	return nil
}

// 私有方法：验证密钥是否被篡改
func (h JWTClient) invalidSecret(tokenString string) bool {
	tokenString, _ = strings.CutPrefix(tokenString, "Bearer ")
	_, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte("wrong-secret"), nil // 故意使用错误密钥测试
	})
	return err == nil // 如果错误密钥能解析，说明原密钥被篡改
}

// 私有方法：验证过期时间
func (h JWTClient) invalidExpire(tokenString string) bool {
	tokenString, _ = strings.CutPrefix(tokenString, "Bearer ")
	claims, err := h.ParseToken(tokenString)
	if err != nil {
		return true
	}
	return time.Now().After(claims.ExpiresAt.Time)
}
