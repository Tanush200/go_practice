package main

import (
	"github.com/gofiber/fiber/v2"
)

func main3() {
	app := fiber.New()

	type User struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Server is running",
		})
	})

	app.Post("/user", func(c *fiber.Ctx) error {
		var body User
		if err := c.BodyParser(&body); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "Invalid Body",
			})
		}
		return c.JSON(fiber.Map{
			"name": body.Name,
			"age":  body.Age,
		})
	})

	app.Listen(":3000")
}
