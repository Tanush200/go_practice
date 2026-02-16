package main

import (
	"github.com/gofiber/fiber/v2"
)

func main6() {
	app := fiber.New()

	type User struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	app.Post("/user/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")

		var body User
		if err := c.BodyParser(&body); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"message": "Invalid Body",
			})
		}

		return c.JSON(fiber.Map{
			"id":   id,
			"name": body.Name,
		})

	})
}
