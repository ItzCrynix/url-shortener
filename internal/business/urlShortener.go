package business

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"url-shortener/internal/utils"
)

//
// Service definition
//

type UrlShortenerService struct {
	EncoderClient UrlShortenerClientInterface
}

type UrlShortenerServiceInterface interface {
	EncodeUrl(url interface{}) *utils.RestResponse
	DecodeUrl(code interface{}) *utils.RestResponse
}

func NewUrlShortenerService(encoderClient UrlShortenerClientInterface) *UrlShortenerService {
	return &UrlShortenerService{
		EncoderClient: encoderClient,
	}
}

//
// Service -> Client definitions
//

type UrlShortenerClientInterface interface {
	SaveShortUrl(encoderRequest *utils.EncoderDBRequest) *utils.RestResponse
	GetBaseUrl(code string) *utils.RestResponse
}

func (urlS *UrlShortenerService) EncodeUrl(url interface{}) *utils.RestResponse {
	urlString, isConverted := url.(string)

	if !isConverted {
		return &utils.RestResponse{
			Body:   nil,
			Status: http.StatusBadRequest,
			Err:    errors.New(utils.INVALID_URL),
		}
	}

	urlHash := sha256.Sum256([]byte(urlString))
	urlCode := fmt.Sprintf("%x", urlHash)[:6]

	request := &utils.EncoderDBRequest{
		Code: urlCode,
		Url:  urlString,
	}

	return urlS.EncoderClient.SaveShortUrl(request)
}

func (urlS *UrlShortenerService) DecodeUrl(code interface{}) *utils.RestResponse {
	codeString, isConverted := code.(string)

	if !isConverted {
		return &utils.RestResponse{
			Body:   nil,
			Status: http.StatusBadRequest,
			Err:    errors.New(utils.INVALID_CODE),
		}
	}

	return urlS.EncoderClient.GetBaseUrl(codeString)
}
