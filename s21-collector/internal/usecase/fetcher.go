package usecase

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"s21-collector/internal/models"
	bookingpb "s21-collector/internal/pb/booking"
	"s21-collector/internal/s21fetcher"
	"slices"
	"strconv"
	"strings"
	"time"
)

func CalendarFetcher(client *s21fetcher.S21Client, login, token, school string, database *sql.DB, bookingServiceClient bookingpb.BookingServiceClient) error {
	now := time.Now()
	events, err := client.FetchCalendar(now, now.AddDate(0, 0, 1))

	if err != nil {
		if strings.Contains(err.Error(), "StatusUnauthorized") {
			bookingServiceClient.SendAlert(context.Background(), &bookingpb.AlertRequest{
				SchoolLogin: login,
				ProjectId:   "",
				ProjectName: "",
				Text:        "Друг, у тебя тебя протух токен, чтобы зайти заново, нажми /start",
			})
			return err
		}
		return err
	}

	// получаем список существующих проектов
	query := `SELECT task_id
						FROM review_slots
						WHERE school_login = $1`
	rows, err := database.Query(query, login)
	if err != nil {
		return err
	}
	defer rows.Close()
	var taskIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(); err != nil {
			return fmt.Errorf("scan error %v", err)
		}
		taskIDs = append(taskIDs, id)
	}

	fmt.Printf("caledar fetched for user %s", login)
	for _, event := range events {
		if event.EventType == "Я проверяю" {
			for _, booking := range event.Bookings {
				var projectId, projectName, student, schoolName string
				if booking.Task == (models.Task{}) {
					projectId = "Еще не добавили"
					projectName = "Еще не добавили"
					student = "пока_пусто"
					schoolName = "the hoods"
				} else {
					projectId = booking.Task.ID
					projectName = booking.Task.GoalID
					student = booking.VerifiableInfo.VerifiableStudents[0].Login
					schoolName = booking.VerifiableInfo.VerifiableStudents[0].School.ShortName
				}

				found := slices.Contains(taskIDs, booking.Task.ID)
				if !found {
					_, err = bookingServiceClient.SendAlert(context.Background(), &bookingpb.AlertRequest{
						SchoolLogin: login,
						ProjectId:   projectId,
						ProjectName: projectName,
						Text: "к тебе записались на проверку: " + "\n\n" +
							"Проект \n" + booking.Task.GoalName + ", \n" +
							"начало в " + booking.EventSlot.Start.In(time.FixedZone("MSK", 3*3600)).Format("02.01 15:04") + " MSK" + ". \n" +
							"Проверяет: " + "" + student + " из " + schoolName,
					})

					if err != nil {
						log.Printf("OnProjectReady error: %v", err)
					}
				}

				timeLeft := booking.EventSlot.Start.Sub(time.Now())
				if timeLeft < 15*time.Minute {
					_, err = bookingServiceClient.SaveSoonProject(context.Background(), &bookingpb.SaveSoonProjectRequest{
						ProjectId:   projectId,
						ProjectName: projectName,
						Reviewer:    login,
						Student:     student,
						Time:        booking.EventSlot.Start.String(),
					})
					if err != nil {
						log.Printf("ошибка сохранения SoonProject %v", err)
						continue
					}
				}

				query := `INSERT INTO event_cache (event_id, school_login)
										VALUES ($1, $2)
										ON CONFLICT (event_id)
										DO UPDATE SET
												event_id = EXCLUDED.event_id,
												school_login = EXCLUDED.school_login`
				_, err = database.Exec(query, booking.ID, login)
				if err != nil {
					log.Printf("DB error adding to event_cache: %v", err)
				}
				log.Printf("Notified Booking manager about booking.ID %s for user %s", booking.ID, login)

			}
		}
	}
	return nil
}

func ReviewsFetcher(client *s21fetcher.S21Client, login, token, school string) ([]models.ActiveRegistration, error) {

	var registrations []models.ActiveRegistration
	now := time.Now()
	events, err := client.FetchCalendar(now, now.AddDate(0, 0, 1))

	if err != nil {
		if strings.Contains(err.Error(), "StatusUnauthorized") {
			fmt.Printf("Ошибка авторизации StatusUnauthorized: %v", err)
			return nil, fmt.Errorf("ошибка авторизации StatusUnauthorized: %v", err)
		}
		fmt.Printf("Ошибка client.FetchCalendar: %v", err)
		return nil, err
	}

	fmt.Printf("caledar fetching for user %s", login)
	for _, event := range events {
		if event.EventType == "Я проверяю" {
			for _, booking := range event.Bookings {
				var projectId, projectName, student, schoolName string
				if booking.Task == (models.Task{}) {
					projectId = "Еще не добавили"
					projectName = "Еще не добавили"
					student = "пока_пусто"
					schoolName = "the hoods"
				} else {
					projectId = booking.Task.ID
					projectName = booking.Task.GoalID
					student = booking.VerifiableInfo.VerifiableStudents[0].Login
					schoolName = booking.VerifiableInfo.VerifiableStudents[0].School.ShortName
				}
				pjctId, _ := strconv.Atoi(projectId)
				registrations = append(registrations, models.ActiveRegistration{
					ProjectName:      projectName,
					StartTime:        booking.EventSlot.Start,
					SchoolLogin:      login,
					ReviewerLogin:    student,
					ReviewerLocation: schoolName,
					ProjectId:        int64(pjctId),
					UpdatedAt:        time.Now(),
				})
			}
		}
	}
	return registrations, nil
}
