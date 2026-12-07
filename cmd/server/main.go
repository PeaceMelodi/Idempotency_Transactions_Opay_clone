package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"github.com/PeaceMelodi/opay_clone/internal/database"
	"github.com/PeaceMelodi/opay_clone/internal/handler"
	"github.com/PeaceMelodi/opay_clone/internal/repository"
)

func main() {
	godotenv.Load()

	databaseConnectionString := os.Getenv("DATABASE_CONNECTION_STRING")
	if databaseConnectionString == "" {
		log.Fatal("DATABASE_CONNECTION_STRING is missing in .env")
	}

	serverPort := os.Getenv("SERVER_PORT")
	if serverPort == "" {
		serverPort = "8080"
	}

	databaseConnectionPool, errorOpeningPool := database.OpenDatabaseConnectionPool(databaseConnectionString)
	if errorOpeningPool != nil {
		log.Fatal(errorOpeningPool)
	}
	defer databaseConnectionPool.Close()

	existingAccounts, errorReadingAccounts := repository.GetAllAccounts(context.Background(), databaseConnectionPool)
	if errorReadingAccounts != nil {
		log.Fatal(errorReadingAccounts)
	}
	if len(existingAccounts) == 0 {
		if errorInsertingAccounts := repository.InsertStartingAccounts(context.Background(), databaseConnectionPool); errorInsertingAccounts != nil {
			log.Fatal(errorInsertingAccounts)
		}
	}

	router := http.NewServeMux()
	router.HandleFunc("POST /transfer/plain", handler.MakePlainTransferHandler(databaseConnectionPool))
	router.HandleFunc("POST /transfer/safe", handler.MakeSafeTransferHandler(databaseConnectionPool))
	router.HandleFunc("GET /state", handler.MakeStateHandler(databaseConnectionPool))
	router.HandleFunc("POST /reset", handler.MakeResetHandler(databaseConnectionPool))

	// serves the Swagger UI page and openapi.yaml
	router.Handle("GET /docs/", http.StripPrefix("/docs/", http.FileServer(http.Dir("docs"))))

	router.Handle("GET /", http.FileServer(http.Dir("web")))

	log.Printf("server is running on http://localhost:%s", serverPort)
	//Swagger page lives
	log.Printf("api docs are at http://localhost:%s/docs/", serverPort)
	if errorRunningServer := http.ListenAndServe(":"+serverPort, router); errorRunningServer != nil {
		log.Fatal(errorRunningServer)
	}
}