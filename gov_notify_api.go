package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

func (state *state_struct) generate_jwt_token() {
	jwt_header := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9."
	service_id := ""
	secret := ""
	payload_map := make(map[string]interface{}, 2)
	payload_map["iss"] = service_id
	payload_map["iat"] = time.Now().Unix()
	// payload := jwt_token_payload_struct{
	// 	iss: service_id,
	// 	iat: time.Now().Unix(),
	// }
	payload_marshall, err := json.Marshal(payload_map)
	if err != nil {
		panic(err)
	}
	payload_base64_encoded := base64.Encoding.Strict(*base64.RawStdEncoding).EncodeToString(payload_marshall)
	fmt.Println("PAYLOAD: ", payload_base64_encoded)
	key := []byte(secret)

	signature := hmac.New(sha256.New, key)
	signature.Write([]byte(fmt.Sprintf("%s%s", jwt_header, payload_base64_encoded)))

	// fmt.Println("HEX: ", hex.EncodeToString(signature.Sum(nil)))
	// fmt.Println("BASE 64: ", base64.RawURLEncoding.EncodeToString(signature.Sum(nil)))
	jwt_auth := fmt.Sprintf("%s%s.%s", jwt_header, payload_base64_encoded, base64.RawURLEncoding.EncodeToString(signature.Sum(nil)))
	state.jwt_token = jwt_auth
}
func (state *state_struct) send_sms_gov_api(template_id string, payload_data_personalisation map[string]interface{}) {

	var payload_data gov_sms_main_struct = gov_sms_main_struct{
		PhoneNumber:     "+44",
		TemplateId:      template_id,
		Personalisation: payload_data_personalisation,
	}

	url := "https://api.notifications.service.gov.uk/v2/notifications/sms"
	json_data_marshal, _ := json.Marshal(payload_data)
	request, err := http.NewRequest("POST", url, bytes.NewBuffer(json_data_marshal))
	if err != nil {
		panic(err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	fmt.Println(state.jwt_token)
	request.Header.Set("Authorization", fmt.Sprintf("Bearer %s", state.jwt_token))
	client := &http.Client{}
	response, err := client.Do(request)
	if err != nil {
		panic(err)
	}
	defer response.Body.Close()
	fmt.Println("response Status:", response.Status)
	fmt.Println("response Headers:", response.Header)
	body, _ := io.ReadAll(response.Body)
	fmt.Println("response Body:", string(body))
}

func (state *state_struct) send_email_gov_api(template_id string, payload_data_personalisation map[string]interface{}) {

	var payload_data gov_sms_main_struct = gov_sms_main_struct{
		EmailAddress:    "",
		TemplateId:      template_id,
		Personalisation: payload_data_personalisation,
	}

	url := "https://api.notifications.service.gov.uk/v2/notifications/email"
	json_data_marshal, _ := json.Marshal(payload_data)
	request, err := http.NewRequest("POST", url, bytes.NewBuffer(json_data_marshal))
	if err != nil {
		panic(err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	fmt.Println(state.jwt_token)
	request.Header.Set("Authorization", fmt.Sprintf("Bearer %s", state.jwt_token))
	client := &http.Client{}
	response, err := client.Do(request)
	if err != nil {
		panic(err)
	}
	defer response.Body.Close()
	fmt.Println("response Status:", response.Status)
	fmt.Println("response Headers:", response.Header)
	body, _ := io.ReadAll(response.Body)
	fmt.Println("response Body:", string(body))
}
