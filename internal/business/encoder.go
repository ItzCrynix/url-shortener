package business

import (
	"errors"
	"net/http"
	"url-shortener/internal/utils"
)

func (urlS *UrlShortenerService) EncodeUrl(url interface{}, headers map[string]string, params map[string]string) *utils.RestResponse {
	if _, isConverted := url.(string); !isConverted {
		return &utils.RestResponse{
			Body:   nil,
			Status: http.StatusBadRequest,
			Err:    errors.New("Error: passed url is not a string"),
		}
	}

	urlString, _ := url.(string)

	return &utils.RestResponse{
		Body:   urlString,
		Status: http.StatusCreated,
	}
}
