package utils

type RestResponse struct {
	Body   interface{}
	Status int
	Err    error
}

type EncoderDBRequest struct {
	Code string
	Url  string
}
