package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

const CLIENT_ID = 6287487
const APP_ID = 6287487
const CLIENT_SECREY = "QbYic1K3lEV5kTGiqlq2"
const APPLICATION_KEY = "CGMMEJLGDIHBABABA"

// Creds holds the TURN server details
type Creds struct {
	Username string
	Password string
	Address  string
}

// origin
//func getVkCreds(joinLink string) (*Creds, error) {
//	client := &http.Client{Timeout: 15 * time.Second}
//	userAgent := "Mozilla/5.0 (X11; Linux x86_64; rv:109.0) Gecko/20100101 Firefox/115.0"
//
//	// Helper to perform POST requests with Form Data
//	doPost := func(apiURL string, values url.Values) (map[string]interface{}, error) {
//		req, _ := http.NewRequest("POST", apiURL, strings.NewReader(values.Encode()))
//		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
//		req.Header.Set("User-Agent", userAgent)
//
//		resp, err := client.Do(req)
//		if err != nil {
//			return nil, err
//		}
//		defer resp.Body.Close()
//
//		body, _ := io.ReadAll(resp.Body)
//		var result map[string]interface{}
//		if err := json.Unmarshal(body, &result); err != nil {
//			return nil, fmt.Errorf("failed to parse JSON: %v", err)
//		}
//		return result, nil
//	}
//
//	// 1. Get Anonymous Token from VK
//	val1 := url.Values{}
//	val1.Set("client_id", strconv.Itoa(CLIENT_ID))
//	val1.Set("client_secret", CLIENT_SECREY)
//	val1.Set("token_type", "messages")
//	val1.Set("version", "1")
//	val1.Set("app_id", strconv.Itoa(APP_ID))
//	res1, err := doPost("https://login.vk.ru/?act=get_anonym_token", val1)
//	if err != nil {
//		return nil, err
//	}
//
//	accessToken := res1["data"].(map[string]interface{})["access_token"].(string)
//
//	// 2. Get Call Token
//	val2 := url.Values{}
//	val2.Set("access_token", accessToken)
//	val2.Set("vk_join_link", joinLink)
//	val2.Set("name", "123")
//	val2.Set("access_token", accessToken)
//	val2.Set("v", "5.274")
//	val2.Set("client_id", strconv.Itoa(CLIENT_ID))
//	res2, err := doPost("https://api.vk.ru/method/calls.getAnonymousToken", val2)
//	if err != nil {
//		return nil, err
//	}
//	// Extract token from nested response
//	respMap := res2["response"].(map[string]interface{})
//	joinToken := respMap["token"].(string)
//
//	// 3. Login to OK.ru Call Backend
//	//data = fmt.Sprintf("%s%s%s", "session_data=%7B%22version%22%3A2%2C%22device_id%22%3A%22", uuid.New(), "%22%2C%22client_version%22%3A1.1%2C%22client_type%22%3A%22SDK_JS%22%7D&method=auth.anonymLogin&format=JSON&application_key=CGMMEJLGDIHBABABA")
//	deviceID := uuid.New().String()
//	val3 := url.Values{}
//	val3.Set("application_key", APPLICATION_KEY)
//	val3.Set("device_id", deviceID)
//	val3.Set("session_data", `{"client_type":"WEB"}`)
//	res3, err := doPost("https://calls.okcdn.ru/fb.do?method=auth.anonymLogin", val3)
//	if err != nil {
//		return nil, err
//	}
//	sessionKey := res3["session_key"].(string)
//
//	// 4. Join Conversation and get TURN info
//	val4 := url.Values{}
//	val4.Set("application_key", APPLICATION_KEY)
//	val4.Set("session_key", sessionKey)
//	val4.Set("joinLink", joinLink)
//	val4.Set("token", joinToken)
//	res4, err := doPost("https://calls.okcdn.ru/fb.do?method=vchat.joinConversationByLink", val4)
//	if err != nil {
//		return nil, err
//	}
//
//	// Navigate the response to find TURN server data
//	ts := res4["turn_server"].(map[string]interface{})
//	rawAddr := ts["urls"].([]interface{})[0].(string)
//
//	// Clean the address (remove turn: and params)
//	addr := strings.TrimPrefix(rawAddr, "turn:")
//	addr = strings.TrimPrefix(addr, "turns:")
//	if idx := strings.Index(addr, "?"); idx != -1 {
//		addr = addr[:idx]
//	}
//
//	return &Creds{
//		Username: ts["username"].(string),
//		Password: ts["credential"].(string),
//		Address:  addr,
//	}, nil
//}

func getVkCreds(link string) (string, string, string, error) {

	doRequest := func(data string, url string) (resp map[string]interface{}, err error) {

		client := &http.Client{
			Timeout: 20 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 100,
				IdleConnTimeout:     90 * time.Second,
			},
		}
		defer client.CloseIdleConnections()
		req, err := http.NewRequest("POST", url, bytes.NewBuffer([]byte(data)))
		if err != nil {
			return nil, err
		}

		req.Header.Add("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:144.0) Gecko/20100101 Firefox/144.0")
		req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

		httpResp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer func() {
			if closeErr := httpResp.Body.Close(); closeErr != nil {
				log.Printf("close response body: %s", closeErr)
			}
		}()

		body, err := io.ReadAll(httpResp.Body)
		if err != nil {
			return nil, err
		}

		err = json.Unmarshal(body, &resp)
		if err != nil {
			return nil, err
		}

		return resp, nil
	}

	var resp map[string]interface{}
	defer func() {
		if r := recover(); r != nil {
			log.Panicf("get TURN creds error: %v\n\n", resp)
		}
	}()

	data := "client_id=6287487&token_type=messages&client_secret=QbYic1K3lEV5kTGiqlq2&version=1&app_id=6287487"
	url := "https://login.vk.ru/?act=get_anonym_token"

	resp, err := doRequest(data, url)
	if err != nil {
		return "", "", "", fmt.Errorf("request error:%s", err)
	}

	token1 := resp["data"].(map[string]interface{})["access_token"].(string)

	data = fmt.Sprintf("vk_join_link=https://vk.com/call/join/%s&name=123&access_token=%s", link, token1)
	url = "https://api.vk.ru/method/calls.getAnonymousToken?v=5.274&client_id=6287487"

	resp, err = doRequest(data, url)
	if err != nil {
		return "", "", "", fmt.Errorf("request error:%s", err)
	}

	token2 := resp["response"].(map[string]interface{})["token"].(string)

	data = fmt.Sprintf("%s%s%s", "session_data=%7B%22version%22%3A2%2C%22device_id%22%3A%22", uuid.New(), "%22%2C%22client_version%22%3A1.1%2C%22client_type%22%3A%22SDK_JS%22%7D&method=auth.anonymLogin&format=JSON&application_key=CGMMEJLGDIHBABABA")
	url = "https://calls.okcdn.ru/fb.do"

	resp, err = doRequest(data, url)
	if err != nil {
		return "", "", "", fmt.Errorf("request error:%s", err)
	}

	token3 := resp["session_key"].(string)

	data = fmt.Sprintf("joinLink=%s&isVideo=false&protocolVersion=5&anonymToken=%s&method=vchat.joinConversationByLink&format=JSON&application_key=CGMMEJLGDIHBABABA&session_key=%s", link, token2, token3)
	url = "https://calls.okcdn.ru/fb.do"

	resp, err = doRequest(data, url)
	if err != nil {
		return "", "", "", fmt.Errorf("request error:%s", err)
	}

	user := resp["turn_server"].(map[string]interface{})["username"].(string)
	pass := resp["turn_server"].(map[string]interface{})["credential"].(string)
	turn := resp["turn_server"].(map[string]interface{})["urls"].([]interface{})[0].(string)

	clean := strings.Split(turn, "?")[0]
	address := strings.TrimPrefix(strings.TrimPrefix(clean, "turn:"), "turns:")

	return user, pass, address, nil
}

func main() {
	// Example join link (replace with a real one)
	// "https://vk.com/call/join/_mquYmAer_XLsKQamCTlvgvLUQhHEh8FkLml-vV15mk"
	testLink := "_mquYmAer_XLsKQamCTlvgvLUQhHEh8FkLml-vV15mk"

	fmt.Println("Fetching credentials...")
	user, pass, address, err := getVkCreds(testLink)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Success!\nAddress:  %s\nUsername: %s\nPassword: %s\n",
		address, user, pass)
}
