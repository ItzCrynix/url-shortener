package handler

import (
	"github.com/gin-gonic/gin"
)

func (urlH *UrlShortenerHandler) EncoderRegister(server *gin.Engine) {
	server.POST("/short", urlH.EncoderHandler)
}

func (urlH *UrlShortenerHandler) EncoderHandler(ctx *gin.Context) {
	requestedUrl := ctx.Query("url")

	response := urlH.UrlShortenerService.EncodeUrl(requestedUrl, nil, nil)

	ctx.JSON(response.Status, response.Body)
}
