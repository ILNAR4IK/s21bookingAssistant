package server

import (
	"booking-manager/internal/models"
	book_pb "booking-manager/internal/pb/booking"
	"booking-manager/internal/pb/collector"
	not_pb "booking-manager/internal/pb/notifier"
	"booking-manager/internal/pb/rocket"
	rok_pb "booking-manager/internal/pb/rocket"
	"context"
	"database/sql"
	"errors"
	"google.golang.org/protobuf/types/known/timestamppb"
	"log"
	"time"
)

type BookingServer struct {
	book_pb.UnimplementedBookingServiceServer
	db       *sql.DB
	notifier not_pb.NotifierServiceClient
	rocket   rok_pb.RocketServiceServer
	rock     rocket.RocketServiceClient
	coll     collector.CollectorServiceClient
}

func NewBookingServer(db *sql.DB, not not_pb.NotifierServiceClient, rock rocket.RocketServiceClient, coll collector.CollectorServiceClient) *BookingServer {
	return &BookingServer{
		db:       db,
		notifier: not,
		rock:     rock,
		coll:     coll,
	}
}

func (s *BookingServer) OnProjectReady(ctx context.Context, req *book_pb.ProjectReadyRequest) (*book_pb.Response, error) {
	log.Printf("Project %s is ready for user %s", req.ProjectName, req.UserId)

	query := `
		INSERT INTO booking_tasks (id, project_id, project_name)
		VALUES ($1, $2, $3)
		RETURNING id
`
	var taskID string
	err := s.db.QueryRowContext(ctx, query, req.UserId, req.ProjectId, req.ProjectName).Scan(&taskID)
	if err != nil {
		log.Printf("Ошибка записи в БД: %v", err)
		return &book_pb.Response{
			Success: false,
			Message: "Database error",
		}, err
	}

	log.Printf("Задача %s создана в статусе WAITING_FOR_USER", taskID)

	//TODO вызов gRPC клиента Notifier-a

	return &book_pb.Response{
		Success: true,
		Message: "Task created",
	}, nil
}

func (s *BookingServer) OnUserDecision(ctx context.Context, req *book_pb.UserDecisionRequest) (*book_pb.Response, error) {
	log.Printf("User %s принял решение: %s для проекта %s", req.UserId, req.Decision, req.TaskId)

	if req.Decision == "START_HUNTING" {
		_, err := s.db.ExecContext(ctx,
			"UPDATE booking_tasks SET status = 'HUNTING' WHERE user_id = $2 AND status = 'WAITING_FOR_USER'", req.UserId, req.TaskId)
		if err != nil {
			return &book_pb.Response{
				Success: false,
				Message: "Update error",
			}, err
		}

		go s.startHunting(req.UserId, req.TaskId)
	}

	return &book_pb.Response{Success: true, Message: "Decision processed"}, nil
}

func (s *BookingServer) startHunting(userId, taskId string) {
	log.Printf("Начинаю ожидание слотов для %s ... ", taskId)

	// TODO цикл который раз в time дергает Collector через gRPC
}

func (s *BookingServer) SendAlert(ctx context.Context, req *book_pb.AlertRequest) (*book_pb.Response, error) {
	log.Printf("Получен ивент для %s: %s", req.SchoolLogin, req.Text)
	message := "Мой друг, " + req.Text + "\nProjectName: " + req.ProjectName + "\nProjectID: " + req.ProjectId
	_, err := s.notifier.SendNotification(ctx, &not_pb.NotificationRequest{
		UserId: req.SchoolLogin,
		Text:   message,
	})

	if err != nil {
		log.Printf("GRPC Error SendNotification для %s: %v", req.SchoolLogin, err)
		return &book_pb.Response{
			Success: false,
			Message: "failed to send notification via notifier",
		}, err
	}

	return &book_pb.Response{
		Success: true,
		Message: "OK",
	}, nil
}

func (s *BookingServer) SaveSoonProject(ctx context.Context, req *book_pb.SaveSoonProjectRequest) (*book_pb.Response, error) {
	log.Printf("получили SendSoonProjectRequest")
	// просто перводим в наш json и потом сохраняем
	var slot models.SoonSlot

	t := req.GetTime()
	slotTime, _ := time.Parse(time.RFC3339, t)

	slot = models.SoonSlot{
		Reviewer:  req.GetReviewer(),
		Student:   req.GetStudent(),
		Time:      slotTime,
		Project:   req.GetProjectName(),
		ProjectID: req.ProjectId,
	}

	// сохраняем в базу
	query := `
		INSERT INTO review_slots (task_id, task_name, school_login, user_under_review, slot_time)
		VALUES ($1, $2, $3, $4, $5)
`
	_, err := s.db.ExecContext(ctx, query, slot.ProjectID, slot.Project, slot.Reviewer, slot.Student, slot.Time)
	if err != nil {
		log.Printf("Ошибка записи в БД: %v", err)
		return &book_pb.Response{
			Success: false,
			Message: "Database error",
		}, err
	}

	log.Println("Задача SaveSoonProject success")

	return &book_pb.Response{
		Success: true,
		Message: " Project created",
	}, nil

}

func (s *BookingServer) UpdateState(ctx context.Context, req *book_pb.UpdateRequest) (*book_pb.UpdateResponse, error) {

	// TODO: 1. Сначала дергаем полное обновление обновление сервиса
	log.Printf("Обращение в UpdateState в Booking manager, ChatId: %s", req.ChatId)

	// 2.потом обращаемся к базе данных и вытягиваем данные

	var userProjects []models.AvailableProject

	userProjectsQuery := `
			SELECT available_slots, closest_slot_time, project_id, project_name, updated_at
			from booking_tasks bt
			join user_settings uc on uc.school_login = bt.school_login
			where uc.tg_id = $1
			order by project_id
`
	rows, err := s.db.QueryContext(ctx, userProjectsQuery, req.ChatId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Print("нет строк в ответе UpdateState")
			return &book_pb.UpdateResponse{
				AvailableProjects:   []*book_pb.AvailableProject{},
				ActiveRegistrations: []*book_pb.ActiveRegistration{},
			}, nil
		}
		log.Printf("ошибка базы данных  для юзерАйди %s: %v", req.ChatId, err)
		return &book_pb.UpdateResponse{
			AvailableProjects:   []*book_pb.AvailableProject{},
			ActiveRegistrations: []*book_pb.ActiveRegistration{},
		}, err
	}
	defer rows.Close()

	for rows.Next() {
		var projectName string
		var slotsCount int
		var closestSlot, updatedAt time.Time
		var projectId int64
		if err := rows.Scan(&slotsCount, &closestSlot, &projectId, &projectName, &updatedAt); err != nil {
			log.Printf("ошибка маппинга результатов запроса для юзерАйди %s: %v", req.ChatId, err)
			return nil, err
		}

		userProjects = append(userProjects, models.AvailableProject{
			ProjectName: projectName,
			SlotsCount:  slotsCount,
			ClosestSlot: closestSlot,
			ProjectId:   projectId,
		})
	}

	log.Printf("Проверили - длина userProjects %d", len(userProjects))

	var reviewRegistrations []models.ActiveRegistration
	reviewRegistrationsQuery := `
			SELECT task_name, user_under_review, slot_time, updated_at
			from review_slots rs
			join user_settings us on us.school_login = rs.school_login
			where us.tg_id = $1
`
	reviewRows, err := s.db.QueryContext(ctx, reviewRegistrationsQuery, req.ChatId)
	if err != nil {
		log.Printf("ошибка базы данных  для юзерАди %s: %v", req.ChatId, err)
		return nil, err
	}
	defer reviewRows.Close()

	for reviewRows.Next() {
		var reviewSlot models.ActiveRegistration
		if err := rows.Scan(&reviewSlot.ProjectName, &reviewSlot.ReviewerLogin, &reviewSlot.StartTime, &reviewSlot.UpdatedAt); err != nil {
			log.Printf("ошибка маппинга результатов запроса для юзерАди %s: %v", req.ChatId, err)
			return nil, err
		}
		reviewRegistrations = append(reviewRegistrations, reviewSlot)
	}
	log.Printf("Проверили - длина reviewRegistrations %d", len(reviewRegistrations))

	// 3. ковертируем из models в protobuf
	var updateResponse book_pb.UpdateResponse
	for _, v := range userProjects {
		project := &book_pb.AvailableProject{
			ProjectName: v.ProjectName,
			SlotsCount:  int32(v.SlotsCount),
			ClosestSlot: timestamppb.New(v.ClosestSlot),
			ProjectId:   v.ProjectId,
			UpdatedAt:   timestamppb.New(v.UpdatedAt),
		}
		updateResponse.AvailableProjects = append(updateResponse.AvailableProjects, project)
	}

	for _, w := range reviewRegistrations {
		updateResponse.ActiveRegistrations = append(updateResponse.ActiveRegistrations, &book_pb.ActiveRegistration{
			ProjectName:      w.ProjectName,
			StartTime:        timestamppb.New(w.StartTime),
			ReviewerLogin:    w.ReviewerLogin,
			ReviewerLocation: w.ReviewerLocation,
			ProjectId:        w.ProjectId,
		})
	}

	log.Printf("размер возвращаемоего &updateResponse.AvailableProjects: %d", len(updateResponse.AvailableProjects))

	return &updateResponse, nil
}

func (s *BookingServer) SaveSchoolLogin(ctx context.Context, req *book_pb.SaveLoginRequest) (*book_pb.SaveLoginResponse, error) {

	// просто сохраняем в базу данных
	query := `
			insert into user_settings(school_login, tg_id)
			values ($1, $2)
			on conflict (school_login)
			do update set
			              tg_id = excluded.tg_id
`
	_, err := s.db.ExecContext(ctx, query,
		req.Login,
		req.TgChatId)
	if err != nil {
		log.Printf("ошибка сохранения логина %s userId %d: %v", req.Login, req.TgChatId, err)
		return &book_pb.SaveLoginResponse{Status: false}, err
	}

	return &book_pb.SaveLoginResponse{Status: true}, nil
}
