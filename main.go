package main

import (
	"database/sql"
	"log"
	"url-shortener/internal/adapter/client"
	handler "url-shortener/internal/adapter/handler"
	service "url-shortener/internal/business"
	"url-shortener/internal/utils"

	"github.com/gin-gonic/gin"
	_ "modernc.org/sqlite"
)

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, X-Requested-With, Content-Type, Accept, Authorization")

		c.Next()
	}
}

func main() {
	server := gin.Default()
	server.Use(CORSMiddleware())

	server.SetTrustedProxies([]string{"192.168.0.1"})

	database, err := sql.Open("sqlite", "local.db")
	if err != nil {
		log.Fatal(utils.DB_FAILED_OPEN)
	}
	defer database.Close()

	if err = database.Ping(); err != nil {
		log.Fatal(utils.DB_FAILED_CONN)
	}

	encoderClient := client.NewUrlShortenerClient(database)

	urlShortenerService := service.NewUrlShortenerService(encoderClient)
	urlShortenerHandler := handler.NewUrlShortenerHandler(urlShortenerService)

	urlShortenerHandler.Register(server)

	if err := server.Run(); err != nil {
		log.Fatal("Error while initializing http server:", err)
	}
}
