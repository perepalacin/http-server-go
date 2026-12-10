package internal

type Request struct {
	Method   string
	Endpoint string
	Protocol string
	Headers  map[string]string
	Body     string
}

func extractRequest(req []byte) (Request, error) {
	tempString := ""
	state := "METHOD"
	for i, c := range req {
		if state == "METHOD" {
			if c == 32 {
				break
			}
			tempString = tempString + string(rune(c))
		}
	}
}
