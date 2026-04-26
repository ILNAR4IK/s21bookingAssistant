package s21fetcher

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	models2 "s21-collector/internal/models"
	"time"
)

func (c *S21Client) FetchCalendar(from, to time.Time) ([]models2.CalendarEvent, error) {
	query := models2.FetchBookedEventsRequest

	reqBody := models2.GraphQLRequest{
		OperationName: "calendarGetEvents",
		Variables: models2.CalendarGetEventsVars{
			To:   to.Format(time.RFC3339),
			From: from.Format(time.RFC3339),
		},
		Query: query,
	}

	bodyBytes, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", S21GraphQLEndpoint, bytes.NewBuffer(bodyBytes))

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("schoolid", c.schoolID)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return nil, fmt.Errorf("StatusUnauthorized: status %d", resp.StatusCode)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("s21 api error: status %d", resp.StatusCode)

	}

	var result models2.CalendarResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result.Data.CalendarEventS21.GetMyCalendarEvents, nil
}
