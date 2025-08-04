package middleware

import (
	"github.com/21Mile/go_MSA_gateway/public"
	"reflect"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/locales/en"
	"github.com/go-playground/locales/zh"
	ut "github.com/go-playground/universal-translator"
	"gopkg.in/go-playground/validator.v9"
	en_translations "gopkg.in/go-playground/validator.v9/translations/en"
	zh_translations "gopkg.in/go-playground/validator.v9/translations/zh"
)

// 设置Translation
func TranslationMiddleware() gin.HandlerFunc {
	// 返回一个闭包函数，作为实际的中间件处理逻辑
	//必须 先注册验证规则，再注册翻译 。因为翻译是为已有的验证规则绑定语言模板的，如果先注册翻译，而验证规则尚未存在，会导致翻译无法正确关联规则。
	return func(c *gin.Context) {
		//参照：https://github.com/go-playground/validator/blob/v9/_examples/translations/main.go

		//设置支持语言
		en := en.New()
		zh := zh.New()

		//设置国际化翻译器
		uni := ut.New(zh, zh, en)
		val := validator.New() //将验证规则的错误信息模板（如 "{0} is required"）替换为具体的字段名，并翻译成指定语言
		//本地静态翻译 ：基于预定义的翻译模板和规则（如 "{0} 填写不正确"），通过占位符替换（如 {0} 替换为字段名）生成错误提示。

		//根据参数取翻译器实例
		locale := c.DefaultQuery("locale", "zh") // 从请求查询参数中获取 locale，默认值为 "zh"
		trans, _ := uni.GetTranslator(locale)
		// TODO:添加翻译器的验证错误处理

		//翻译器注册到validator，根据语言设置字段标签和自定义验证规则
		switch locale {
		case "en": // 注册英文默认翻译规则
			en_translations.RegisterDefaultTranslations(val, trans)
			// 设置字段标签解析函数：从结构体字段的 `en_comment` 标签中获取字段名（英文）
			val.RegisterTagNameFunc(func(fld reflect.StructField) string {
				return fld.Tag.Get("en_comment")
			})
			break
		default:
			// 注册中文默认翻译规则（默认情况）
			zh_translations.RegisterDefaultTranslations(val, trans)
			// 设置字段标签解析函数：从结构体字段的 `comment` 标签中获取字段名（中文）
			val.RegisterTagNameFunc(func(fld reflect.StructField) string { //使用反射实现
				return fld.Tag.Get("comment")
			})

			// Step 1 :自定义验证方法
			//https://github.com/go-playground/validator/blob/v9/_examples/custom-validation/main.go
			val.RegisterValidation("valid_username", func(fl validator.FieldLevel) bool {
				return fl.Field().String() == "admin" //验证:输入的管理员必须是admin
			})
			// 服务名验证 (注意要6个字符以上)
			val.RegisterValidation("valid_service_name", func(fl validator.FieldLevel) bool {
				match, _ := regexp.Match(`^[a-zA-Z0-9_]{6,128}$`, []byte(fl.Field().String()))
				// fmt.Printf("match:%b,%s\n", match, fl.Field().String())
				return match
			})
			val.RegisterValidation("valid_rule", func(fl validator.FieldLevel) bool {
				match, _ := regexp.Match(`^\S+$`, []byte(fl.Field().String())) //	match, _ := regexp.Match(`\S+`, []byte(fl.Field().String()))
				return match
			})
			val.RegisterValidation("valid_url_rewrite", func(fl validator.FieldLevel) bool {
				if fl.Field().String() == "" {
					return true // 非必填字段
				}
				// URL重写规则必须成对，才可以校验通过
				for _, ms := range strings.Split(fl.Field().String(), "\n") {
					if len(strings.Split(ms, " ")) != 2 {
						return false
					}
				}
				return true
			})
			val.RegisterValidation("valid_header_transfor", func(fl validator.FieldLevel) bool {
				return true
			})
			val.RegisterValidation("valid_ip_port_list", func(fl validator.FieldLevel) bool {
				if fl.Field().String() == "" {
					return true
				}
				// IP的格式必须是 IP:Port ，并且权重和IP是等量的：牵涉到两个字段的校验，在这里只校验文本格式
				for _, item := range strings.Split(fl.Field().String(), ",") {
					matched, _ := regexp.Match(`^((25[0-5]|2[0-4]\d|1\d{2}|[1-9]?\d)\.){3}(25[0-5]|2[0-4]\d|1\d{2}|[1-9]?\d):([1-9][0-9]{0,4})$`, []byte(item)) //ip_addr
					if !matched {
						return false
					}
				}
				return true
			})
			val.RegisterValidation("valid_weight_list", func(fl validator.FieldLevel) bool {
				// 校验权重，必须每行都是整型
				for _, ms := range strings.Split(fl.Field().String(), ",") { //前端用\n分割，后端用逗号分割
					match, _ := regexp.Match(`^\d+$`, []byte(ms))
					if match == false {
						return false
					}
				}
				return true
			})
			// 只校验IP，而不校验port
			val.RegisterValidation("valid_ip_list", func(fl validator.FieldLevel) bool {
				if fl.Field().String() == "" {
					return true
				}
				for _, item := range strings.Split(fl.Field().String(), ",") {
					matched, _ := regexp.Match(`^((25[0-5]|2[0-4]\d|1\d{2}|[1-9]?\d)\.){3}(25[0-5]|2[0-4]\d|1\d{2}|[1-9]?\d)$`, []byte(item)) //ip_addr
					if !matched {
						return false
					}
				}
				return true
			})

			//Step 2 :自定义验证器 ,翻译注册
			//https://github.com/go-playground/validator/blob/v9/_examples/translations/main.go
			val.RegisterTranslation("valid_username", trans, func(ut ut.Translator) error {
				return ut.Add("valid_username", "{0} 填写不正确", true) // 添加翻译模板：{0} 会被字段名替换
			}, func(ut ut.Translator, fe validator.FieldError) string {
				t, _ := ut.T("valid_username", fe.Field()) // 格式化翻译结果
				return t
			})

			val.RegisterTranslation("valid_service_name", trans, func(ut ut.Translator) error {
				return ut.Add("valid_service_name", "{0} 不符合输入格式", true)
			}, func(ut ut.Translator, fe validator.FieldError) string {
				t, _ := ut.T("valid_service_name", fe.Field())
				return t
			})

			val.RegisterTranslation("valid_rule", trans, func(ut ut.Translator) error {
				return ut.Add("valid_rule", "{0} 必须是非空字符", true)
			}, func(ut ut.Translator, fe validator.FieldError) string {
				t, _ := ut.T("valid_rule", fe.Field())
				return t
			})

			val.RegisterTranslation("valid_url_rewrite", trans, func(ut ut.Translator) error {
				return ut.Add("valid_url_rewrite", "{0} 不符合输入格式", true)
			}, func(ut ut.Translator, fe validator.FieldError) string {
				t, _ := ut.T("valid_url_rewrite", fe.Field())
				return t
			})

			val.RegisterTranslation("valid_ipportlist", trans, func(ut ut.Translator) error {
				return ut.Add("valid_ipportlist", "{0} 不符合输入格式", true)
			}, func(ut ut.Translator, fe validator.FieldError) string {
				t, _ := ut.T("valid_ipportlist", fe.Field())
				return t
			})
			val.RegisterTranslation("valid_ip_port_list", trans, func(ut ut.Translator) error {
				return ut.Add("valid_ip_port_list", "{0} 不符合输入格式", true)
			}, func(ut ut.Translator, fe validator.FieldError) string {
				t, _ := ut.T("valid_ip_port_list", fe.Field())
				return t
			})
			val.RegisterTranslation("valid_weightlist", trans, func(ut ut.Translator) error {
				return ut.Add("valid_weightlist", "{0} 不符合输入格式", true)
			}, func(ut ut.Translator, fe validator.FieldError) string {
				t, _ := ut.T("valid_weightlist", fe.Field())
				return t
			})

			break
		}
		c.Set(public.TranslatorKey, trans)
		c.Set(public.ValidatorKey, val)
		c.Next()
	}
}
