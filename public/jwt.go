package public

import (
	"errors"
	"time"

	"github.com/dgrijalva/jwt-go"
)

type MyCustomClaims struct {
	Foo string `json:"foo"` //自定义字段
	jwt.StandardClaims
}

func Decode(tokenString string) (string, error) {
	token, err := jwt.ParseWithClaims(tokenString, &MyCustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		return JWTSignKey, nil
	})
	if err != nil {
		return "", err
	}
	if claims, ok := token.Claims.(*MyCustomClaims); ok {
		if claims.StandardClaims.ExpiresAt < time.Now().Unix() {
			return "", errors.New("request expired")
		}
		if claims.Foo != "test" {
			return "", errors.New("sign foo error")
		}
		return claims.Foo, nil
	} else {
		return "", err
	}
}

func Encode(foo string) (string, error) {
	mySigningKey := JWTSignKey
	claims := MyCustomClaims{
		foo,
		jwt.StandardClaims{
			ExpiresAt: time.Now().Add(time.Second * 20).Unix(),
			Issuer:    "test",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(mySigningKey)
}

// --- 自定义的加密和解密，丢弃了Foo字段和myStandardClaims结构体设计 ---
func ClaimsEncode(claims jwt.StandardClaims) (string, error) {

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(JWTSignKey)
}

func ClaimsDecode(tokenString string) (*jwt.StandardClaims, error) {
	// 这里自己进行了超时的验证
	token, err := jwt.ParseWithClaims(tokenString, &jwt.StandardClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(JWTSignKey), nil
	})
	if err != nil {
		return nil, err
	}
	// 这里用类型断言进行类型转换
	if claims, ok := token.Claims.(*jwt.StandardClaims); ok {
		if claims.ExpiresAt < time.Now().Unix() {
			return nil, errors.New("request expired")
		}
		return claims, nil
	} else {
		return nil, err
	}
}
