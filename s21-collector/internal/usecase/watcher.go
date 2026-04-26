package usecase

import (
	"context"
	"database/sql"
	"log"
	bookingpb "s21-collector/internal/pb/booking"
	"s21-collector/internal/s21fetcher"
	"strconv"
	"time"
)

// Проверка новых записей,
// Пользователи берутся из user_tokens
// Результаты сразу сохраняются в
func RunWatcher(database *sql.DB, bookingClient bookingpb.BookingServiceClient) {
	log.Printf("Запущен runWatcher")
	rows, err := database.Query(`
							SELECT school_login, token_id, school_id
							FROM user_tokens`)
	if err != nil {
		log.Printf("DB error: %v", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var login, token, school string // school_login, token_id и school_id
		rows.Scan(&login, &token, &school)

		log.Printf("Достаем юзера %s", login)
		client := s21fetcher.NewS21Client(token, school)
		err := CalendarFetcher(client, login, token, school, database, bookingClient)
		if err != nil {
			log.Printf("Fetcher Error for user %s: %v", login, err)
			continue
		}

		/*// 1. Получение userId
		userId, err := client.FetchGetCurrentUser()
		if err != nil {
			log.Printf("Ошибка client.FetchGetCurrentUser %v", err)
		}
		log.Printf(" пойманный userId %s\n", userId)*/

		projects, err := client.FetchGetStudentInReviewsProjects(login)
		if err != nil {
			log.Printf("Ошибка client.FetchGetStudentInReviewsProjects %v", err)
		}
		log.Printf("Количество пойманных подходящих project %d\n", len(projects))

		for _, project := range projects {
			log.Printf("Найден проект %s под названием %s для user %s\n", project.TaskId, project.Name, login)
			currentTaskId, err := client.FetchCalendarGetModule(project.TaskId)
			if err != nil {
				log.Printf("Ошибка client.FetchCalendarGetModule %v", err)
			}
			log.Printf("Найденный currentTaskId %s\n", currentTaskId)

			// Определяем окно для поиска проверок для проекта currentTaskId
			from := time.Now()
			to := time.Now().Add(6 * time.Hour)
			slots, err := client.FetchTimeslots(from, to, currentTaskId)
			if err != nil {
				log.Printf("Ошибка client.FetchTimeslots %v", err)
			}
			log.Printf("количество пойманных окон на проверку %d\n", len(slots))
			var message string = "\n"
			var foundTotal = len(slots)
			var earliestSlot string
			if foundTotal > 0 {
				log.Printf("количество пойманных слотов на проверку %d\n", foundTotal)
				earliestSlot = slots[0].ValidStartTimes[0].In(time.FixedZone("MSK", 3*3600)).Format("02.01 15:04") + " MSK" + "\n"
				for _, slotWindow := range slots {
					for _, slot := range slotWindow.ValidStartTimes {
						message += strconv.Itoa(foundTotal) + ": " + slot.In(time.FixedZone("MSK", 3*3600)).Format("02.01 15:04") + " MSK" + "\n"
					}
					// message += slot.Start.Format("Wed 11:06") + " "
				}

				// если есть новые слоты, отправляем сообщение через booking manager
				_, _ = bookingClient.SendAlert(context.Background(), &bookingpb.AlertRequest{
					SchoolLogin: login,
					ProjectId:   currentTaskId,
					ProjectName: project.Name,
					Text: "Дружище, есть возможность записаться на проверку в течение следующих 6 часов.\n" +
						strconv.Itoa(foundTotal) + " окон.\n" +
						" Ближайшее окно в " + earliestSlot,
				})
			}

			// выбор пользователем слота
			/*
				// Получение lastAnserId по calendarGetModule
				lastAnswerID, err := client.FetchLastAnserID(moduleId) // 71963
				if err != nil {
					log.Printf("Ошибка client.FetchLastAnserID %v", err)
				}
				log.Printf("пойманный lastAnswerID %s\n", lastAnswerID)

				// переводим время
				startTime := time.Now() // из ответа от пользователя

				// записываемся calendarAddBookingToEventSlot
				bookingId, err := client.Fetch_сalendarAddBookingToEventSlot(lastAnswerID, startTime) // 71963
				if err != nil {
					log.Printf("Ошибка client.FetchLastAnserID %v", err)
				}
				log.Printf("пойманный bookingId %s\n", lastAnswerID)

				// удаление PRP
				success, err := client.Fetch_removeP2P(bookingId) // 71963
				if err != nil {
					log.Printf("Ошибка client.Fetch_removeP2P %v", err)
				}
				log.Printf("пойманный success Fetch_removeP2P  %v\n", success)*/
		}
	}
}
