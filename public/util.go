package public

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
)

func GenSaltPassword(salt, password string) string {
	//1 基于password生成sha256的字符串
	s1 := sha256.New()
	s1.Write([]byte(password))
	str1 := fmt.Sprintf("%x", s1.Sum(nil)) //十六进制转换
	//2 将sha256加密的password和salt组合，再进行一次sha256的处理，就得到了加盐的密码
	s2 := sha256.New()
	s2.Write([]byte(str1 + salt))
	str2 := fmt.Sprintf("%x", s2.Sum(nil)) //十六进制转换

	return str2
}

// MD5 md5加密
func MD5(s string) string {
	h := md5.New()
	io.WriteString(h, s)
	return fmt.Sprintf("%x", h.Sum(nil))
}

// json
func Obj2Json(s interface{}) string {
	bts, err := json.Marshal(s)
	if err != nil {
		log.Println(err)
	}
	return string(bts)
}

func InStringSlice(slice []string, str string) bool {
	for _, item := range slice {
		if str == item {
			return true
		}
	}
	return false
}

// base64 encode
func StrToBase64(str string) string {
	encoded := base64.URLEncoding.EncodeToString([]byte(str))
	return encoded
}

// base64 decode
func Base64ToStr(str string) (string, error) {
	decoded, err := base64.URLEncoding.DecodeString(str)
	if err != nil {
		return "", err
	}
	return string(decoded), nil
}
