package authorization

import (
	"net/http"
	"strings"
	utils "routing/utils"
)

type AuthorisationFunc interface {
	 Authorize (req *http.Request) (utils.AuthResponse , error)
}

var authorizers = map[utils.AuthType]AuthorisationFunc{}

const (
	AuthNone utils.AuthType = "none"
	AuthJWT utils.AuthType = "jwt"
	AuthCert utils.AuthType = "cert"
	AuthOauth utils.AuthType = "Oauth"
)

func RegisterAuth(t utils.AuthType, a AuthorisationFunc) {
    authorizers[t] = a
}

func Authorizer(req *http.Request) (utils.AuthResponse, error) {
	authType := detectAuthorizationType(req)

	if authType == AuthNone {
		return utils.AuthResponse {
			OK: false,
			Status: http.StatusUnauthorized,
			Message: " No Authentication Detected",
		},nil
	}

	a := authorizers[authType]

	if a == nil {
		return utils.AuthResponse{
			OK: false,
			Status: http.StatusUnauthorized,
			Message: " No Authorizer Function Detected",
		}, nil
	} 
	res, err := a.Authorize(req)
	if err == nil {
		res.UsedAuth = authType
	}
	return res , err
}

func detectAuthorizationType(req *http.Request) (utils.AuthType) {
	// Detect mTLS
	if req.TLS != nil && len(req.TLS.PeerCertificates) > 0 {
		return AuthCert
	}

	// Detect JWT
	auth := req.Header.Get("Authorization")
	if auth == "" {
		return AuthNone
	}

	parts := strings.SplitN(auth, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return AuthNone
	}

	token := parts[1]
	if strings.Count(token, ".") == 2 {
		return AuthJWT
	}

	// Otherwise return Oauth
	return AuthOauth
}
