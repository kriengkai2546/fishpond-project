package main

import (
	"backend/db"
	"backend/router"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	_ "github.com/lib/pq"
)

func main() {
	app := fiber.New()

	app.Use(cors.New())

	database := db.SetupDatabase()
	db.Migrate(database)

	defer database.Close()

	router.SetupRoutes(app, database)

	log.Fatal(app.Listen(":8080"))
}
