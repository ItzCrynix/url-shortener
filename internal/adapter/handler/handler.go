package handler

import (
	service "url-shortener/internal/business"

	"github.com/gin-gonic/gin"
)

type UrlShortenerHandler struct {
	UrlShortenerService service.UrlShortenerServiceInterface
}

func NewUrlShortenerHandler(urlShortenerService service.UrlShortenerServiceInterface) *UrlShortenerHandler {
	return &UrlShortenerHandler{
		UrlShortenerService: urlShortenerService,
	}
}

func (urlH *UrlShortenerHandler) Register(server *gin.Engine) {
	urlH.EncoderRegister(server)
}
