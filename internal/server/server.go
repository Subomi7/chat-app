package server

import (
    "log"

    "github.com/gofiber/fiber/v2"
)

func NewServer() *fiber.App {
    app := fiber.New()

    // Example route
    app.Get("/", func(c *fiber.Ctx) error {
        return c.SendString("Chat server running...")
    })

    return app
}

func Start(app *fiber.App, port string) {
    log.Fatal(app.Listen(":" + port))
}
