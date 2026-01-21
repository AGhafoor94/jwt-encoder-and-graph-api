package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
)

const graph_base_uri string = "https://graph.microsoft.com/v1.0/"
const client_id string = ""
const client_secret string = ""
const tenant_id string = ""

func (state *state_struct) get_access_token_graph_api_call() {
	graph_token_url := fmt.Sprintf("https://login.microsoft.com/%s/oauth2/v2.0/token", tenant_id)

	graph_token_data := url.Values{}
	graph_token_data.Add("client_id", client_id)
	graph_token_data.Add("client_secret", client_secret)
	graph_token_data.Add("scope", "https://graph.microsoft.com/.default")
	graph_token_data.Add("grant_type", "client_credentials")
	request, err := http.NewRequest("POST", graph_token_url, strings.NewReader(graph_token_data.Encode()))
	// request.Header.Set("X-Custom-Header", "myvalue")
	if err != nil {
		panic(err)
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("Accept", "application/json")
	client := &http.Client{}
	response_access_token_api, err := client.Do(request)
	if err != nil {
		panic(err)
	}
	defer response_access_token_api.Body.Close()

	// fmt.Println("response Status:", response_access_token_api.Status)
	// fmt.Println("response Headers:", response_access_token_api.Header)
	body, _ := io.ReadAll(response_access_token_api.Body)
	var graph_api_token api_token_struct
	json.Unmarshal(body, &graph_api_token)
	// fmt.Println("response Body:", string(body))
	// fmt.Println("Token:", graph_api_token.AccessToken)
	state.access_token_state = graph_api_token.AccessToken
}
func (state *state_struct) get_file_from_sharepoint(file_id string) {
	const site_id string = ""
	url_link := fmt.Sprintf("%ssites/%s/drive/items/%s/content", graph_base_uri, site_id, file_id)
	request, err := http.NewRequest("GET", url_link, nil)
	if err != nil {
		panic(err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Authorization", fmt.Sprintf("Bearer %s", state.access_token_state))
	client := &http.Client{}
	response, err := client.Do(request)
	if err != nil {
		panic(err)
	}
	// fmt.Println("response Status:", response.Status)
	// fmt.Println("response Headers:", response.Header)
	// body, _ := io.ReadAll(response.Body)
	source_file, err := os.OpenFile("C:\\Users\\adnan.ghafoor\\Downloads\\testfile.xlsx", os.O_CREATE, os.FileMode(os.O_CREATE))
	if err != nil {
		panic(err)
	}
	defer source_file.Close()
	_, err = io.Copy(source_file, response.Body)
	if err != nil {
		panic(err)
	}
	// io.Copy(source_file, response.Body)
	// fmt.Println("response Body:", string(body))
}
