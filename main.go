package main

import (
	"log"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"go-fiber-postgres/types"	
	"go-fiber-postgres/routes"
)

func main() {
	godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	r := routes.Repository{
		DB: db,
	}
	app := fiber.New()
	r.SetupRoutes(app)
	app.listen(":8080")
}