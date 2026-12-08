package internal

type Response struct {
	Method        string
	Protocol      string
	Status        int
	ContentType   string
	ContentLength int
	ResponseBody  string
}

func NewResponseBuilder() *NewResponseBuilder
