package utils

const (
	DB_CONFLICT    = "DB: This short url was already created"
	DB_FAILED_CONN = "DB: Could not connect to the database"
	DB_FAILED_OPEN = "DB: Could not open the database file"
	DB_NOT_FOUND   = "DB: Could not find a url binded to this code"
	INVALID_URL    = "REQUEST: Invalid url"
	INVALID_CODE   = "REQUEST: Invalid short url code"
)
