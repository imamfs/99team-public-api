package main

import (
	"99team-public-api/config"
	"99team-public-api/internal/handler"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {

	// load environment variables from .env file
	env, err := config.LoadConfig(".env")
	if err != nil {
		panic(err)
	}

	// define configuration struct
	cfg := config.Config{
		BaseUserServiceURL:    env["BASE_USER_SERVICE_URL"],
		BaseListingServiceURL: env["BASE_LISTING_SERVICE_URL"],
		ListingsURL:           env["LISTING_SERVICE_URL"],
		UsersURL:              env["USER_SERVICE_URL"],
		AppPort:               env["APP_PORT"],
	}

	// initialize handler with configuration
	handler := handler.NewPublicApiHandler(cfg)

	// set up Gin router and define routes
	router := gin.Default()
	api := router.Group("/public-api")
	api.GET("/listings", handler.Listings)
	api.POST("/listings", handler.CreateListing)
	api.POST("/users", handler.CreateUser)

	server := http.Server{
		Addr:    cfg.AppPort,
		Handler: router,
	}

	// start the server
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		panic(err)
	}

}
