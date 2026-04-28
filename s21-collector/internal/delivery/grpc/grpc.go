package grpc

import (
	"context"
	"database/sql"
	"google.golang.org/protobuf/types/known/timestamppb"
	"log"
	"s21-collector/internal/auth"
	"s21-collector/internal/models"
	bookingpb "s21-collector/internal/pb/booking"
	collectorpb "s21-collector/internal/pb/collector"
	"s21-collector/internal/s21fetcher"
	"s21-collector/internal/usecase"
	"strconv"
	"time"
)

type CollectorServer struct {
	collectorpb.UnimplementedCollectorServiceServer
	bookingpb.UnimplementedBookingServiceServer
	Db       *sql.DB
	Auth     *auth.AuthClient
	BmClient bookingpb.BookingServiceClient
}

func (s *CollectorServer) GetAvailableSlots(ctx context.Context, request *collectorpb.SlotsRequest) (*collectorpb.SlotsResponse, error) {
	log.Printf("Запрос слотов для Юзера %s и проекта %s", request.UserId, request.ProjectId)
	var login, token, school string

	err := s.Db.QueryRowContext(ctx, "SELECT school_login, token_id, school_id FROM user_tokens").Scan(&login, &token, &school)
	if err != nil {
		log.Printf("DB error: %v", err)
		return nil, err
	}

	client := s21fetcher.NewS21Client(token, school)
	from := time.Now()
	to := time.Now().Add(5 * 24 * time.Hour)

	// Достать открытые слоту по проекту
	nameLessTimeSlots, err := client.FetchTimeslots(from, to, request.ProjectId)
	if err != nil {
		log.Printf("Ошибка получения FetchTimeslots: %v ", err)
		return nil, err
	}

	var pbSlots []*collectorpb.Slot
	for _, ts := range nameLessTimeSlots {
		pbSlots = append(pbSlots, &collectorpb.Slot{
			StarTime: ts.Start.Format("02.01 15:04"),
		})
		log.Printf("ts %v ", pbSlots)
	}

	log.Printf("Получено %d FetchTimeslots для юзера: %s ", len(pbSlots), "login")
	return &collectorpb.SlotsResponse{
		Slots: pbSlots,
	}, nil
}

// TODO: Бронирование слота за собой
func (s *CollectorServer) BookSlot(ctx context.Context, request *collectorpb.BookRequest) (*collectorpb.BookResponse, error) {
	log.Printf("Запрос на бронирование слота %s для юзера %s", request.SlotId, request.UserId)
	return &collectorpb.BookResponse{}, nil
}

func (s *CollectorServer) AuthorizeUser(ctx context.Context, req *collectorpb.AuthRequest) (*collectorpb.AuthResponse, error) {
	log.Printf("Запрос авторизации для логина: %s", req.Login)

	realToken, err := s.Auth.Login(req.Login, req.Password)
	if err != nil {
		log.Printf("Ошибка авторизации %v", err)
		return &collectorpb.AuthResponse{
			Success: false,
			Message: "Не удалось войти в школу 21. Проверьте логин и пароль",
		}, nil
	}

	_, err = s.BmClient.SaveSchoolLogin(ctx, &bookingpb.SaveLoginRequest{
		Login:    req.Login,
		TgChatId: req.TgChatId,
	})
	if err != nil {
		log.Printf("error saveSchoolLogin over grpc booking manager: %v", err)
		return &collectorpb.AuthResponse{
			Success: false,
			Message: "GRPC booking manager Error",
		}, nil
	}

	log.Printf("Успешно отправили юзера %s в базу booking manager", req.Login)

	_, err = s.Db.ExecContext(ctx, `
		INSERT INTO user_tokens (school_login, token_id, school_id)
		VALUES ($1, $2, $3)
		ON CONFLICT (school_login) DO UPDATE SET token_id = EXCLUDED.token_id
`, req.Login, realToken, req.SchoolId)

	if err != nil {
		log.Printf("Ошибка обращения к базе данных user_tokens %v", err)
		return &collectorpb.AuthResponse{
			Success: false,
			Message: "Database Error",
		}, nil
	}

	log.Println("Процесс авторизации успешен. user_tokens обновлена")
	return &collectorpb.AuthResponse{
		Success: true,
		Message: "OK",
	}, nil
}

func (s *CollectorServer) UpdateReviews(ctx context.Context, req *collectorpb.CalendarRequest) (*collectorpb.ReviewsResponse, error) {

	var registrations []models.ActiveRegistration
	database := s.Db
	login := req.SchoolLogin
	var token, school string // school_login, token_id и school_id
	log.Printf("Запущен метод UpdateTasks")
	err := database.QueryRowContext(ctx, `
							SELECT token_id, school_id
							FROM user_tokens
							where school_login = $1
							`, req.SchoolLogin).Scan(&token, &school)
	if err != nil {
		log.Printf("DB error in UpdateTasks: %v", err)
		return nil, err
	}

	client := s21fetcher.NewS21Client(token, school)

	registrations, err = usecase.ReviewsFetcher(client, login, token, school)
	if err != nil {
		log.Printf("Fetcher Error for user %s: %v", login, err)
		return nil, err
	}

	log.Printf("found %d registrations", len(registrations))

	var pbReviews collectorpb.ReviewsResponse
	for _, v := range registrations {
		pbReviews.Review = append(pbReviews.Review, &collectorpb.Review{
			TaskId:          strconv.FormatInt(v.ProjectId, 10),
			TaskName:        v.ProjectName,
			UserUnderReview: v.ReviewerLogin,
			SlotTime:        timestamppb.New(v.StartTime),
		})
	}

	return &pbReviews, err
}

func (s *CollectorServer) UpdateTasks(ctx context.Context, req *collectorpb.CalendarRequest) (*collectorpb.TasksRepsonse, error) {

	database := s.Db
	login := req.SchoolLogin
	var token, school string // school_login, token_id и school_id
	log.Printf("Запущен метод UpdateTasks")
	err := database.QueryRowContext(ctx, `
							SELECT token_id, school_id
							FROM user_tokens
							where school_login = $1
							`, req.SchoolLogin).Scan(&token, &school)
	if err != nil {
		log.Printf("DB  error in UpdateReviews: %v", err)
		return nil, err
	}

	client := s21fetcher.NewS21Client(token, school)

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
	log.Printf("Количество пойманных проектов %d\n", len(projects))
	var pbResponse collectorpb.TasksRepsonse
	pbResponse.Task = make([]*collectorpb.Task, len(projects))

	var count = 0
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
		//var earliestSlot string
		if foundTotal > 0 {
			log.Printf("количество пойманных слотов на проверку %d\n", foundTotal)
			//			earliestSlot = slots[0].ValidStartTimes[0].In(time.FixedZone("MSK", 3*3600)).Format("02.01 15:04") + " MSK" + "\n"
			for _, slotWindow := range slots {
				for _, slot := range slotWindow.ValidStartTimes {
					message += strconv.Itoa(foundTotal) + ": " + slot.In(time.FixedZone("MSK", 3*3600)).Format("02.01 15:04") + " MSK" + "\n"
				}
				// message += slot.Start.Format("Wed 11:06") + " "
			}

			// если есть новые слоты, отправляем сообщение через booking manager
			/*	_, _ = bookingClient.SendAlert(context.Background(), &bookingpb.AlertRequest{
				SchoolLogin: login,
				ProjectId:   currentTaskId,
				ProjectName: project.Name,
				Text: "Дружище, есть возможность записаться на проверку в течение следующих 6 часов.\n" +
					strconv.Itoa(foundTotal) + " окон.\n" +
					" Ближайшее окно в " + earliestSlot,
			})*/

			pbResponse.Task[count] = &collectorpb.Task{
				AvailableSlots:  strconv.Itoa(foundTotal),
				ClosestSlotTime: timestamppb.New(slots[0].ValidStartTimes[0]),
				ProjectId:       project.TaskId,
				ProjectName:     project.Name,
			}
			count++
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

	return &pbResponse, err
}
