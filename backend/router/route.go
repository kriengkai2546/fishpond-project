package router

import (
	"backend/handler"
	"backend/repository"
	"backend/service"
	"database/sql"
	"log"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App, db *sql.DB) {
	//connect database to repository
	roundRepository := repository.NewRoundRepositoryDB(db)
	pondRepository := repository.NewPondRepositoryDB(db)
	fishRepository := repository.NewFishRepositoryDB(db)
	transactionRepository := repository.NewTransactionRepositoryDB(db)

	//connect repository to service
	roundService := service.NewRoundService(roundRepository)
	pondService := service.NewPondService(pondRepository)
	fishService := service.NewFishService(fishRepository)
	transactionService := service.NewTransactionService(transactionRepository)

	//connect service to handler
	roundHandler := handler.NewRoundHandler(roundService)
	pondHandler := handler.NewPondHandler(pondService)
	fishHandler := handler.NewFishHandler(fishService)
	transactionHandler := handler.NewTransactionHandler(transactionService)

	app.Post("/round", roundHandler.NewRound)
	app.Get("/round", roundHandler.GetAllRounds)
	app.Get("/round/:round_id", roundHandler.GetRoundById)
	app.Delete("/round/:round_id", roundHandler.DeleteRoundById)

	app.Post("/pond", pondHandler.CreatePond)
	app.Get("/pond", pondHandler.GetALLPonds)
	app.Get("/pond/:pond_id", pondHandler.GetPondById)
	app.Put("/pond/:pond_id/edit-round", pondHandler.EditPondByRoundId)
	app.Delete("/pond/:pond_id", pondHandler.DeletePondById)

	app.Post("/pond/:pond_id/fish", fishHandler.CreateFish)
	app.Get("/pond/:pond_id/fish", fishHandler.GetFishesByPondId)
	app.Get("/fish", fishHandler.GetFishes)

	app.Post("round/:round_id/transaction", transactionHandler.CreateTransaction)
	app.Get("round/:round_id/transaction", transactionHandler.GetTransactionByRoundId)

	log.Fatal(app.Listen(":8080"))
}
