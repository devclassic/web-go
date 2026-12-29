package main

import (
	"embed"
	"web-go/db"
	"web-go/router"
	"web-go/utils"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/static"
	"github.com/joho/godotenv"
)

//go:embed public
var publicFS embed.FS

func main() {
	godotenv.Load()
	db.Init()

	app := fiber.New()

	app.Use(cors.New())

	app.Use("/", static.New("public", static.Config{
		FS: publicFS,
	}))

	router.Init(app)

	app.Listen(utils.Getenv("SERVER_ADDR", ":2222"))
}
