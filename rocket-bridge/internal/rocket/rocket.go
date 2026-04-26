package rocket

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"rocket-bridge/internal/models"
	"strconv"
	"time"
)

type Client struct {
	httpClient  *http.Client
	rocketLogin string
	rocketPass  string
	baseUrl     string
}

func NewtClient(rocketLogin, rocketPass, rocketURL string) *Client {
	return &Client{
		httpClient:  &http.Client{Timeout: 20 * time.Second},
		rocketLogin: rocketLogin,
		rocketPass:  rocketPass,
		baseUrl:     rocketURL,
	}
}

func (r *Client) Auth(ctx context.Context) (models.AuthResponse, error) {
	reqBody := models.LoginRequest{
		User:     r.rocketLogin,
		Password: r.rocketPass,
	}
	dmApi := "/api/v1/login"
	url := r.baseUrl + dmApi

	bodyBytes, _ := json.Marshal(reqBody)
	req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	/*	dump, err := httputil.DumpRequest(req, true)
		if err != nil {
			log.Printf("ошибка вывода дампа запроса: %v", err)
		} else {
			log.Printf("запрос:\n %s \n", string(dump))
		}*/

	resp, err := r.httpClient.Do(req)
	if err != nil {
		log.Printf("ошибка отправки запроса httpClient.Do в Auth")
		return models.AuthResponse{}, fmt.Errorf("ошибка отправки запроса httpClient.Do в Auth: %v", err)
	}

	/*	dump, err = httputil.DumpResponse(resp, true)
		if err != nil {
			log.Printf("ошибка вывода дампа ответа: %v", err)
		} else {
			log.Printf("ответ:\n %s \n", string(dump))
		}*/

	var result models.AuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return models.AuthResponse{}, fmt.Errorf("ошибка декодирования models.AuthResponse JSON: %v", err)
	}

	// Сохранение токена

	return result, nil
}

func (r *Client) SendMessage(ctx context.Context, userID, authToken, receiver, message string) error {

	// Создаем команату

	dmApi := "/api/v1/method.call/createDirectMessage"
	url := r.baseUrl + dmApi
	sessionId := rand.IntN(100)
	sId := strconv.Itoa(sessionId)

	createMessage := models.CreateDirectMessageRequest{
		Msg:    "method",
		ID:     sId,
		Method: "createDirectMessage",
		Params: []string{receiver},
	}

	createMessageBytes, _ := json.Marshal(createMessage)

	log.Printf("createDirectMessage createMessageBytes: \n%s", string(createMessageBytes))

	reqBody := models.Payload{
		Message: string(createMessageBytes),
	}

	bodyBytes, _ := json.Marshal(reqBody)
	log.Printf("createDirectMessage bodyBytes: \n%s", string(bodyBytes))

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-Id", userID)
	req.Header.Set("X-Auth-Token", authToken)

	resp, err := r.httpClient.Do(req)
	if err != nil {
		log.Printf("Ошибка отправки сообщения в рокет: %v", err)
		return fmt.Errorf("ошибка отправки сообщения в рокет: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Printf("Ошибка авторизации: ствтус %d", resp.StatusCode)
		return fmt.Errorf("ошибка авторизации: ствтус %d", resp.StatusCode)
	}

	var result models.Response
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("ошибка декодирования JSON 1: %v", err)
	}

	var createMessageResponse models.CreateDirectMessageResponse
	if err := json.Unmarshal([]byte(result.Message), &createMessageResponse); err != nil {
		return fmt.Errorf("ошибка декодирования JSON 2: %v", err)
	}

	// Отправляем сообщение

	sendMessageApi := "/api/v1/method.call/sendMessage"
	sendMessUrl := r.baseUrl + sendMessageApi
	secondRand := rand.IntN(100)
	uuidRand := strconv.Itoa(rand.IntN(9000) + 1000)

	sendMessage := models.SendMessageRequest{
		Msg:    "method",
		Id:     secondRand,
		Method: "sendMessage",
		Params: []models.SendMessageParams{
			{
				Id:  uuidRand,                         //ранодом
				Rid: createMessageResponse.Result.Rid, // room id
				Msg: message,
			},
		},
	}
	sendMessageBytes, _ := json.Marshal(sendMessage)

	sendMessBody := models.Payload{
		Message: string(sendMessageBytes),
	}

	sendMessBodyBytes, _ := json.Marshal(sendMessBody)
	req, _ = http.NewRequest("POST", sendMessUrl, bytes.NewBuffer(sendMessBodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-Id", userID)
	req.Header.Set("X-Auth-Token", authToken)

	resp, err = r.httpClient.Do(req)
	if err != nil {
		log.Printf("Ошибка отправки сообщения в рокет: %v", err)
		return fmt.Errorf("ошибка отправки сообщения в рокет: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Printf("Ошибка отправки сообщения в рокет: ствтус %d", resp.StatusCode)
		return fmt.Errorf("ошибка отправки сообщения в рокет: ствтус %d", resp.StatusCode)
	}

	var sendResult models.Response
	if err := json.NewDecoder(resp.Body).Decode(&sendResult); err != nil {
		return fmt.Errorf("ошибка декодирования JSON 3: %v", err)
	}

	if sendResult.Success != true {
		return fmt.Errorf("sendResult.Success != true")
	}
	return nil
}
