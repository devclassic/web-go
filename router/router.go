package router

import (
	"web-go/db"
	"web-go/models"
	"web-go/utils"

	"github.com/gofiber/fiber/v3"
)

func Init(app *fiber.App) {
	// 前台路由
	{
		home := app.Group("/api/client")

		home.Get("/", func(ctx fiber.Ctx) error {
			var users []models.User
			db.DB.Find(&users)
			return utils.Result(ctx, 200, "获取数据成功", users)
		})
	}

	// 后台路由
	{
		admin := app.Group("/api/admin")

		admin.Get("/add", func(ctx fiber.Ctx) error {
			user := &models.User{
				Name: "whr001",
				Age:  35,
			}
			db.DB.Create(user)
			return utils.Result(ctx, 200, "添加数据成功")
		})
	}
}
