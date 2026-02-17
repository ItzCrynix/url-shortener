package main

import (
	"fmt"
	"net/http"
	handler "url-shortener/internal/adapter/handler"
	service "url-shortener/internal/business"

	"github.com/gin-gonic/gin"
)

func main() {
	server := gin.Default()
	server.Use(gin.Logger())

	server.SetTrustedProxies([]string{"192.168.0.1"})

	server.GET("/", func(ctx *gin.Context) {
		fmt.Printf("Client IP address: %s\n", ctx.ClientIP())
		ctx.JSON(http.StatusOK, "Hello World!")
	})

	UrlShortenerService := service.NewUrlShortenerService()
	UrlShortenerHandler := handler.NewUrlShortenerHandler(UrlShortenerService)

	UrlShortenerHandler.Register(server)

	if err := server.Run(); err != nil {
		fmt.Println("Error while initializing http server...")
	}
}
