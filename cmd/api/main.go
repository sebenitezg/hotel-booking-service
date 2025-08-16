package main

import (
	"log"

	"github.com/go-playground/validator/v10"

	"github.com/sebenitezg/hotel-booking-service/config"
	ApplicationReservation "github.com/sebenitezg/hotel-booking-service/internal/application/reservation"
	"github.com/sebenitezg/hotel-booking-service/internal/infrastructure/database"
	"github.com/sebenitezg/hotel-booking-service/internal/infrastructure/logger"
	InfrastructureReservation "github.com/sebenitezg/hotel-booking-service/internal/infrastructure/persistence/postgres/reservation"
	"github.com/sebenitezg/hotel-booking-service/internal/infrastructure/server/rest"
	InterfaceReservation "github.com/sebenitezg/hotel-booking-service/internal/interface/http/reservation"
)

func main() {

	// Load global configurations
	configs, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Error loading configurations: %v", err)
	}

	// Initialize Logger
	logger.GetLogger(configs.Server.DebugMode)
	defer logger.CloseLogger()

	// Validator service
	validatorInstance := validator.New()

	// Create DB connection
	database := database.NewBunPostgresConnection(configs.Database)

	// Initialize HTTP Server
	httpServer := rest.NewHTTPServer(configs.Server)

	// Setup Repositories
	reservationRepository := InfrastructureReservation.NewBunRepository(database)

	// Setup Services
	reservationApplication := ApplicationReservation.NewReservationService(reservationRepository)

	// Initialize Controllers
	InterfaceReservation.NewController(httpServer, validatorInstance, reservationApplication)

	httpServer.Start()
}
