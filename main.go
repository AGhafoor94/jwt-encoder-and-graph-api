package main

import (
	"fmt"
)

func main() {
	var state state_struct
	fmt.Println(state.access_token_state)
	state.get_access_token_graph_api_call()
	item_id := ""
	state.get_file_from_sharepoint(item_id)
	state.generate_jwt_token()

	payload_sms_data_personalisation := make(map[string]interface{}, 2)
	payload_sms_data_personalisation["first_name"] = "App"
	payload_sms_data_personalisation["link"] = "elfsnhs.co.uk"
	state.send_sms_gov_api("Template ID", payload_sms_data_personalisation)

	payload_email_data_personalisation := make(map[string]interface{}, 3)
	payload_email_data_personalisation["header"] = "Email Header"
	payload_email_data_personalisation["sub_header"] = "Please visit this link."
	payload_email_data_personalisation["content"] = "This is a test from the app to see if the content can be added"
	state.send_email_gov_api("Template ID", payload_email_data_personalisation)
}
