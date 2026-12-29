package utils

import (
	"os"

	"github.com/gofiber/fiber/v3"
)

// 获取环境变量
func Getenv(key, defval string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defval
}

// 结构返回
func Result(ctx fiber.Ctx, code int, message string, data ...any) error {
	type Result struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    any    `json:"data,omitempty"`
	}
	result := Result{Code: code, Message: message}
	if len(data) > 0 {
		result.Data = data[0]
	}
	return ctx.JSON(result)
}
