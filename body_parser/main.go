package main

import (
	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	type Order struct {
		Items []string `json:"items"`
	}

	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Server is running",
		})
	})

	app.Post("/users", func(c *fiber.Ctx) error {
		var body Order
		if err := c.BodyParser(&body); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"message": "Invalid Body",
			})
		}
		return c.JSON(body)
	})

	app.Listen(":3000")
}
