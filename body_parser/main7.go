package main

import (
	"github.com/gofiber/fiber/v2"
)

func main7() {
	app := fiber.New()

	type User struct {
		Name     string `json:"name"`
		Age      int    `json:"age,omitempty"`
		Password string `json:"-"`
	}

	app.Post("/user", func(c *fiber.Ctx) error {
		var body User

		if err := c.BodyParser(&body); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "Invalid body",
			})
		}

		if body.Name == "" {
			return c.Status(400).JSON(fiber.Map{
				"error": "Name is required",
			})
		}

		if body.Age <= 0 {
			return c.Status(400).JSON(fiber.Map{
				"error": "Age must be greater than 0",
			})
		}

		return c.JSON(body)
	})

}
