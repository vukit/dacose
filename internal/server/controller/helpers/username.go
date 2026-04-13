package helpers

import "net/http"

func GetUsername(request *http.Request) string {
	username, _, ok := request.BasicAuth()
	if !ok {
		username = "unknown"
	}

	return username
}
