package model

type Discover struct {
	AuthUrl   string `json:"auth_url"   doc:"OIDC authorization endpoint URL"`
	TokenUrl  string `json:"token_url"  doc:"OIDC token endpoint URL"`
	LogoutUrl string `json:"logout_url" doc:"OIDC logout endpoint URL"`
	ClientID  string `json:"client_id"  doc:"OAuth2 client ID"`
}
