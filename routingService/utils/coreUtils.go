package utils

import (
	"io"
	"net/http"
	"strings"
)

func TransformRequest(req *http.Request, route RouteConfig) (*http.Request, error) {
	newPath := req.URL.Path
	if route.StripPrefix {
		newPath = strings.TrimPrefix(newPath, route.Path)
	}

	backendURL := route.Target + newPath + "?" + req.URL.RawQuery

	newReq, err := http.NewRequest(req.Method, backendURL, req.Body)
	if err != nil {
		return nil, err
	}

	for k, v := range req.Header {
		newReq.Header[k] = v
	}

	newReq.Header.Set("X-Gateway-Trace-Id", "1234") //TODO: Use a function to generate random Id

	return newReq, nil
}

func HandleBackendResponse(w http.ResponseWriter, resp *http.Response) {
	for k, v := range resp.Header {
		w.Header()[k] = v
	}

	w.WriteHeader(resp.StatusCode)

	io.Copy(w, resp.Body)
	resp.Body.Close()
}
