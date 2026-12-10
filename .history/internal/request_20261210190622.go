type Request struct {
	Method   string
	Endpoint string
	Protocol string
	Headers  map[string]string
	Body     string
}