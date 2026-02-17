package utils

type RestResponse struct {
	Body   interface{}
	Status int
	Err    error
}
