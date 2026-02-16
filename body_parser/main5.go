package main

import (
	"github.com/gofiber/fiber/v2"
)

func main5() {

	app := fiber.New()
	type User struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	app.Post("/user", func(c *fiber.Ctx) error {
		id := c.Get("id")

		var body User

		if err := c.BodyParser(&body); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"message": "Invalid Body",
			})
		}
		return c.JSON(fiber.Map{
			"id":   id,
			"name": body.Name,
			"age":  body.Age,
		})

	})

	app.Listen(":3000")
}
