package main

import (
	"github.com/gofiber/fiber/v2"
)

func main2() {
	app := fiber.New()

	type Adress struct {
		City    string `json:"city"`
		Pincode int    `json:"pincode"`
	}

	type User struct {
		Name   string `json:"name"`
		Adress Adress `json:"address"`
	}

	app.Post("/user", func(c *fiber.Ctx) error {
		var body User

		if err := c.BodyParser(&body); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "Invalid Body",
			})
		}

		return c.JSON(body)
	})

	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Server is running",
		})
	})

	app.Listen(":3000")
}
