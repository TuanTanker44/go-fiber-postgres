package routes

import (
	"github.com/gofiber/fiber/v2"
	"go-fiber-postgres/types"
)

func (r *Repository) SetupRoutes(app *fiber.App) {
	api := app.Group("/api")
	api.Post("/create-book", r.CreateBook)
	api.Delete("/delete-book/:id", r.DeleteBook)
	api.Get("/get-book/:id", r.GetBookByID)
	api.Get("/books", r.GetBooks)
}