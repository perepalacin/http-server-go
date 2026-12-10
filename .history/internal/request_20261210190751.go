type Request struct {
	Method   string
	Endpoint string
	Protocol string
	Headers  map[string]string
	Body     string
}

func extractRequest(req []byte) (Request, error) {
	tempString := ""

}