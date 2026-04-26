package s21fetcher

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	models2 "s21-collector/internal/models"
	"strconv"
	"time"
)

// Достаем доступные временные слоты для записи на проверку
func (c *S21Client) FetchTimeslots(from, to time.Time, taskId string) ([]models2.CalendarNamelessTimeSlot, error) {
	log.Printf("FetchTimeslots параметры FROM: %s, TO: %s, taskId :%s  \n",
		from.Format("02.01 15:04"),
		to.Format("02.01 15:04"),
		taskId)
	query := models2.TimeslotsRequest

	reqBody := models2.GraphQLRequest{
		OperationName: "calendarGetNameLessStudentTimeslotsForReview",
		Query:         query,
		Variables: models2.CalendarGetEventsVars{
			From:   from.Format(time.RFC3339),
			To:     to.Format(time.RFC3339),
			TaskId: taskId,
		},
	}

	bodyBytes, _ := json.Marshal(reqBody)
	// log.Printf("\n\n request:\n\n%s\n\n", string(bodyBytes))
	req, err := http.NewRequest("POST", S21GraphQLEndpoint, bytes.NewBuffer(bodyBytes))
	if err != nil {
		log.Printf("error making request to graphQL: %v", req.Body)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)
	//TODO: Добавить проверку валидации школьного айди
	req.Header.Set("schoolid", c.schoolID)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Printf("error making request to graphQL: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("s21 api error: status %d", resp.StatusCode)
	}
	// log.Printf("Получили ответ FetchTimeslots статус %d \n", resp.StatusCode)

	var result models2.TimeslotsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result.Data.Student.GetNameLessStudentTimeslotsForReview.TimeSlots, nil
}

func (c *S21Client) FetchGetCurrentUser() (string, error) {
	log.Print("getCurrentUser initialized")

	reqBody := models2.GraphQLRequest{
		OperationName: "getCurrentUser",
		Query:         models2.GetUserIdRequest_getCurrentUser,
		Variables:     models2.CalendarGetEventsVars{},
	}

	bodyBytes, _ := json.Marshal(reqBody)
	// log.Printf("\n\n request:\n\n%s\n\n", string(bodyBytes))
	req, err := http.NewRequest("POST", S21GraphQLEndpoint, bytes.NewBuffer(bodyBytes))
	if err != nil {
		log.Printf("error making FetchGetCurrentUser request to graphQL: %v", req.Body)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)
	//TODO: Добавить проверку валидации школьного айди
	req.Header.Set("schoolid", c.schoolID)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Printf("error making FetchGetCurrentUser request to graphQL: %v", err)
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("FetchGetCurrentUser resp.StatusCode error: status %d", resp.StatusCode)
		return "", fmt.Errorf("FetchGetCurrentUser resp.StatusCode error: status %d", resp.StatusCode)
	}
	// log.Printf("Получили ответ FetchTimeslots статус %d \n", resp.StatusCode)

	var result models2.GetCurrentUserResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("error making FetchGetCurrentUser request json.NewDecoder: %v", err)
		return "", err
	}
	return result.Data.User.GetCurrentUser.ID, nil
}

func (c *S21Client) FetchGetStudentCurrentProjects(userId string) (map[int]struct {
	TaskId string
	Name   string
}, error) {
	log.Print("getStudentCurrentProjects initialized")

	reqBody := models2.GraphQLRequest{
		OperationName: "getStudentCurrentProjects",
		Query:         models2.GetGoalId_getStudentCurrentProjects,
		Variables: models2.CalendarGetEventsVars{
			UserId: userId,
		},
	}

	bodyBytes, _ := json.Marshal(reqBody)
	// log.Printf("\n\n request:\n\n%s\n\n", string(bodyBytes))
	req, err := http.NewRequest("POST", S21GraphQLEndpoint, bytes.NewBuffer(bodyBytes))
	if err != nil {
		log.Printf("error making getStudentCurrentProjects request to graphQL: %v", req.Body)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)
	//TODO: Добавить проверку валидации школьного айди
	req.Header.Set("schoolid", c.schoolID)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Printf("error making getStudentCurrentProjects request to graphQL: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("FetchGetStudentCurrentProjects resp.StatusCode error: status %d", resp.StatusCode)
		return nil, fmt.Errorf("FetchGetStudentCurrentProjects resp.StatusCode error: status %d", resp.StatusCode)
	}

	var result models2.GetStudentCurrentProjectsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("error making FetchGetStudentCurrentProjects request json.NewDecoder: %v", err)
		return nil, err
	}

	projects := make(map[int]struct {
		TaskId string
		Name   string
	})
	var count int
	for _, studentProject := range result.Data.Student.GetStudentCurrentProjects {
		if studentProject.GoalStatus == "P2P_EVALUATIONS" {
			count++
			projects[count] = struct {
				TaskId string
				Name   string
			}{
				TaskId: strconv.Itoa(*studentProject.GoalId),
				Name:   studentProject.Name,
			}
		}
	}

	return projects, nil
}

// 2. Получение проектов студента в статусе на ревью.
// Получекние мапы с goalId проектов (необходимо передать $userId)
func (c *S21Client) FetchGetStudentInReviewsProjects(login string) (map[int]struct {
	TaskId string
	Name   string
}, error) {
	log.Print("FetchGetStudentInReviewsProjects initialized")

	requestURL := fmt.Sprintf("https://platform.21-school.ru/services/21-school/api/v1/participants/%s/projects?limit=1000&offset=0&status=IN_REVIEWS", login)

	// log.Printf("\n\n requestURL:\n\n%s\n\n", requestURL)
	req, err := http.NewRequest("GET", requestURL, nil)
	if err != nil {
		log.Printf("error making FetchGetStudentInReviewsProjects request: %v", req.Body)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)
	//TODO: Добавить проверку валидации школьного айди
	//req.Header.Set("schoolid", c.schoolID)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Printf("error making FetchGetStudentInReviewsProjects request to graphQL: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("FetchGetStudentInReviewsProjects resp.StatusCode error: status %d", resp.StatusCode)
		return nil, fmt.Errorf("FetchGetStudentInReviewsProjects resp.StatusCode error: status %d", resp.StatusCode)
	}

	var result models2.InReviewsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("error making FetchGetStudentInReviewsProjects request json.NewDecoder: %v", err)
		return nil, err
	}

	projects := make(map[int]struct {
		TaskId string
		Name   string
	})
	var count int
	for _, studentProject := range result.Projects {
		count++
		projects[count] = struct {
			TaskId string
			Name   string
		}{
			TaskId: strconv.Itoa(studentProject.ID),
			Name:   studentProject.Title,
		}
	}

	return projects, nil
}

// 3. Получение taskId (нужно подставить $moduleId)
func (c *S21Client) FetchCalendarGetModule(moduleId string) (string, error) {
	log.Print("calendarGetModule initialized")

	reqBody := models2.GraphQLRequest{
		OperationName: "calendarGetModule",
		Query:         models2.GetTaskIdRequest_calendarGetModule,
		Variables: models2.CalendarGetEventsVars{
			ModuleId: moduleId,
		},
	}

	bodyBytes, _ := json.Marshal(reqBody)
	req, err := http.NewRequest("POST", S21GraphQLEndpoint, bytes.NewBuffer(bodyBytes))
	if err != nil {
		log.Printf("error making FetchСalendarGetModule request to graphQL: %v", req.Body)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)
	//TODO: Добавить проверку валидации школьного айди
	req.Header.Set("schoolid", c.schoolID)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Printf("error making calendarGetModule request to graphQL: %v", err)
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("FetchCalendarGetModule resp.StatusCode error: status %d", resp.StatusCode)
		return "", fmt.Errorf("FetchCalendarGetModule resp.StatusCode error: status %d", resp.StatusCode)
	}

	var result models2.CalendarGetModuleResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("error making FetchCalendarGetModule request json.NewDecoder: %v", err)
		return "", err
	}

	return result.Data.Student.GetModuleById.CurrentTask.TaskId, nil
}
