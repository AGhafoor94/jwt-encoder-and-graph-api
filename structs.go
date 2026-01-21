package main

type state_struct struct {
	access_token_state string
	jwt_token          string
}

type api_token_struct struct {
	AccessToken string `json:"access_token"`
}

type jwt_token_payload_struct struct {
	iss string
	iat int64
}

type gov_sms_main_struct struct {
	PhoneNumber  string `json:"phone_number,omitempty"`
	EmailAddress string `json:"email_address,omitempty"`
	TemplateId   string `json:"template_id"`
	// Personalisation gov_sms_personalisation_struct `json:"personalisation"`
	Personalisation map[string]interface{} `json:"personalisation"`
}
