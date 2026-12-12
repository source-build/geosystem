package remotecontrol

type RequestError struct{ Message string }

func (e *RequestError) Error() string { return e.Message }
func denied(message string) error     { return &RequestError{Message: message} }
