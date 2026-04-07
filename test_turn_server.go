package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
)

const (
	ClientID    = "6287487" // ЗАМЕНИТЕ на ID вашего Standalone-приложения
	RedirectURL = "https://oauth.vk.com/blank.html"
	APIVersion  = "5.131"
)

type IceServer struct {
	Urls       []string `json:"urls"`
	Username   string   `json:"username,omitempty"`
	Credential string   `json:"credential,omitempty"`
}

type VKResponse struct {
	Response struct {
		IceServers []IceServer `json:"ice_servers"`
	} `json:"response"`
	Error struct {
		ErrorCode int    `json:"error_code"`
		ErrorMsg  string `json:"error_msg"`
	} `json:"error"`
}

// Открывает ссылку в браузере в зависимости от ОС
func openBrowser(url string) {
	var err error
	switch runtime.GOOS {
	case "linux":
		err = exec.Command("xdg-open", url).Run()
	case "windows":
		err = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Run()
	case "darwin":
		err = exec.Command("open", url).Run()
	}
	if err != nil {
		fmt.Printf("Не удалось открыть браузер, перейдите вручную: %s\n", url)
	}
}

func main() {
	// 1. Формируем ссылку для авторизации
	// Права: video (для звонков/ICE), offline (бессрочный токен)
	authURL := fmt.Sprintf(
		"https://oauth.vk.com/authorize?client_id=%s&display=page&redirect_uri=%s&scope=video,offline&response_type=token&v=%s",
		ClientID, RedirectURL, APIVersion,
	)

	fmt.Println("Открываю браузер для авторизации...")
	openBrowser(authURL)

	// 2. VK перенаправит на blank.html#access_token=...
	// Из-за ограничений безопасности браузера, токен после '#' не передается на сервер.
	// Поэтому в консольных утилитах проще всего попросить пользователя скопировать финальный URL.
	fmt.Println("\nПосле подтверждения прав вас перенаправит на пустую страницу.")
	fmt.Print("Скопируйте весь URL этой страницы и вставьте сюда: ")

	var fullURL string
	fmt.Scanln(&fullURL)

	// 3. Извлекаем токен из URL
	u, err := url.Parse(fullURL)
	if err != nil {
		fmt.Println("Ошибка парсинга URL")
		return
	}

	// Токен находится в фрагменте (#), парсим его как Query
	fragment := u.Fragment
	values, _ := url.ParseQuery(fragment)
	token := values.Get("access_token")

	if token == "" {
		fmt.Println("Токен не найден в ссылке.")
		return
	}

	fmt.Println("\nТокен получен. Запрашиваю параметры TURN...")

	// 4. Запрос к API
	servers, err := getTurnParameters(token)
	if err != nil {
		fmt.Printf("Ошибка API: %v\n", err)
		return
	}

	// 5. Вывод результата
	fmt.Printf("\nНайдено ICE серверов: %d\n", len(servers))
	for i, s := range servers {
		fmt.Printf("[%d] URLs: %v\n", i+1, s.Urls)
		if s.Username != "" {
			fmt.Printf("    User: %s\n    Cred: %s\n", s.Username, s.Credential)
		}
	}
}

func getTurnParameters(token string) ([]IceServer, error) {
	apiURL := "https://api.vk.com/method/messages.getCallConfig"
	fullURL := fmt.Sprintf("%s?access_token=%s&v=%s", apiURL, token, APIVersion)

	resp, err := http.Get(fullURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var vkResp VKResponse
	json.Unmarshal(body, &vkResp)

	if vkResp.Error.ErrorCode != 0 {
		return nil, fmt.Errorf("[%d] %s", vkResp.Error.ErrorCode, vkResp.Error.ErrorMsg)
	}

	return vkResp.Response.IceServers, nil
}
