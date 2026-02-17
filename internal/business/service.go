package business

import "url-shortener/internal/utils"

type UrlShortenerService struct{}

type UrlShortenerServiceInterface interface {
	EncodeUrl(url interface{}, headers map[string]string, params map[string]string) *utils.RestResponse
}

func NewUrlShortenerService() *UrlShortenerService {
	return &UrlShortenerService{}
}
