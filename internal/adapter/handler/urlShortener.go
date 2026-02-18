package handler

import (
	"errors"
	"net/http"
	service "url-shortener/internal/business"
	"url-shortener/internal/utils"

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
	server.POST("/short", urlH.EncoderHandler)
	server.GET("/:code", urlH.DecoderHandler)
}

//
// Handler Functions
//

func (urlH *UrlShortenerHandler) EncoderHandler(ctx *gin.Context) {
	requestedUrl := ctx.Query("url")
	if requestedUrl == "" {
		ctx.JSON(http.StatusBadRequest, &utils.RestResponse{
			Err: errors.New(utils.INVALID_URL),
		})
	}

	response := urlH.UrlShortenerService.EncodeUrl(requestedUrl)

	if response.Status != http.StatusCreated {
		ctx.JSON(response.Status, response.Err)
	}

	ctx.JSON(response.Status, response.Body)
}

func (urlH *UrlShortenerHandler) DecoderHandler(ctx *gin.Context) {
	urlCode := ctx.Param("code")
	if urlCode == "" {
		ctx.JSON(http.StatusBadRequest, &utils.RestResponse{
			Err: errors.New(utils.INVALID_CODE),
		})
	}

	response := urlH.UrlShortenerService.DecodeUrl(urlCode)

	ctx.JSON(response.Status, response.Body)
}
