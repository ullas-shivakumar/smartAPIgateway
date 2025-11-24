package utils

type RouteConfig struct {
	Path        string
	Target      string
	StripPrefix bool
	Method      string
	Auth        AuthConfig
}

type AuthConfig struct {
	Enabled  bool
	AuthType string
}
