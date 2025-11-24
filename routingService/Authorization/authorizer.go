package authorization

import (
	"net/http"
)

type AuthType interface {
	Authorize() bool
}

// Add a new struct for any new type of authentication you want to support

func Authorizer(req *http.Request) bool {
	// This should 	call getAuthorizationType
	return false
}

func getAuthorizationType() {
	// This function should call the appropriate Authorize metod using the request
}
