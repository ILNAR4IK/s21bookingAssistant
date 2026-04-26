package s21fetcher

import (
	"net/http"
	"time"
)

type S21Client struct {
	httpClient *http.Client
	token      string
	schoolID   string
}

func NewS21Client(token, schoolID string) *S21Client {
	return &S21Client{
		httpClient: &http.Client{Timeout: 20 * time.Second},
		token:      token,
		schoolID:   schoolID,
	}
}

const S21GraphQLEndpoint = "https://platform.21-school.ru/services/graphql"
