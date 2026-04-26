package models

type InReviewsResponse struct {
	Projects []struct {
		ID     int    `json:"id"`
		Title  string `json:"title"`
		Type   string `json:"type"`
		Status string `json:"status"`
	} `json:"projects"`
}
