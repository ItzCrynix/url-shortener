package client

import (
	"database/sql"
	"errors"
	"net/http"
	"url-shortener/internal/utils"
)

type UrlShortenerClient struct {
	Database *sql.DB
}

func NewUrlShortenerClient(database *sql.DB) *UrlShortenerClient {
	return &UrlShortenerClient{
		Database: database,
	}
}

func (enc *UrlShortenerClient) SaveShortUrl(encoderRequest *utils.EncoderDBRequest) *utils.RestResponse {
	_, err := enc.Database.Exec(`INSERT INTO urls (code, base_url) VALUES (?, ?)`, encoderRequest.Code, encoderRequest.Url)
	if err != nil {
		return &utils.RestResponse{
			Body:   nil,
			Err:    errors.New(utils.DB_CONFLICT),
			Status: http.StatusConflict,
		}
	}

	return &utils.RestResponse{
		Body:   encoderRequest,
		Status: http.StatusCreated,
	}
}

func (enc *UrlShortenerClient) GetBaseUrl(code string) *utils.RestResponse {
	result := enc.Database.QueryRow(`SELECT base_url FROM urls WHERE code = ?`, code)

	var url string = ""
	if err := result.Scan(&url); err != nil || url == "" {
		return &utils.RestResponse{
			Body:   nil,
			Err:    errors.New(utils.DB_NOT_FOUND),
			Status: http.StatusNotFound,
		}
	}

	return &utils.RestResponse{
		Body:   url,
		Status: http.StatusOK,
	}
}
