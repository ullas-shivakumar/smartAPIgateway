package utils

type AuthResponse struct {
	OK  bool
	Status int 
	Message string 
	Subject string
	Claims map[string]any 
	UsedAuth AuthType

}

type AuthType string