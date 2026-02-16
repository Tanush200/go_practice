package main

import (
	"github.com/gofiber/fiber/v2"
)

type Product struct {
	Name  string `json:"name"`
	Price int    `json:"price"`
}

type Cart struct {
	Products []Product `json:"products"`
}

func main4() {
	app := fiber.New()

	app.Post("/cart", func(c *fiber.Ctx) error {
		var body Cart
		if err := c.BodyParser(&body); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"message": "Invalid Body",
			})
		}
		return c.JSON(body)
	})
}
