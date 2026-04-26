package usecase

import (
	"booking-manager/internal/collector"
	"booking-manager/internal/models"
	"booking-manager/internal/repository"
	"booking-manager/internal/schoolNotifier"
	"context"
	"log"
	"time"
)

type BookingUseCase struct {
	repo      repository.Repository
	notifier  schoolNotifier.SchoolNotifier
	collector collector.Collector
}

func NewBooking(repo *repository.PostgresRepository, notifier *schoolNotifier.RocketNotifier) *BookingUseCase {
	return &BookingUseCase{
		repo:     repo,
		notifier: notifier,
	}
}

func (usecase *BookingUseCase) SoonSlotsManager(ctx context.Context) {
	interval := 10 * time.Minute

	not := time.Now()
	nextTick := not.Truncate(interval).Add(interval)

	select {
	case <-ctx.Done():
		return
	case <-time.After(time.Until(nextTick)):
		usecase.runCheck(ctx)
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("Booking UseCase: Остановка....")
			return
		case <-ticker.C: // смс по слотам через 15 минут
			usecase.runCheck(ctx)
		}
	}
}

func (usecase *BookingUseCase) runCheck(ctx context.Context) {
	// достаем его проекты через 15 минут
	var soonSlots []models.SoonSlot
	soonSlots, err := usecase.repo.GetSoonSlots(ctx)
	if err != nil {
		log.Printf("Ошибка Получения SoonSlots: %v", err)
		return
	}
	log.Printf("длина soonSlots: %d", len(soonSlots))
	log.Printf("содержимее soonSlots: %v", soonSlots)
	// по каждому юзеру проверяем включен ли автоответчик и достаем контакты
	for _, slot := range soonSlots {
		log.Printf("Проверяем узера: %s", slot.Reviewer)
		var studentState models.StudentState
		studentState, err = usecase.repo.GetState(ctx, slot.Reviewer)
		if err != nil {
			log.Printf("Ошибка Получения repo.GetState: %v", err)
			continue
		}
		if studentState.AutoResponderState == false {
			continue
		}
		// делаем рассылку в рокет если есть проект через rocket
		message := "Scannerr AutoResponder on the line \n " +
			"You've got a review with a peer " + slot.Reviewer + " for a project " + slot.Project + " at " + slot.Time.In(time.FixedZone("MSK", 3*60*60)).Format("15:04") + " Moscow Time.\n" +
			"The student is offline at the moment.\n" +
			"Please contact him in telegram: @" + studentState.TgName

		err = usecase.notifier.SendMessage(ctx, slot.Student, message)
		if err != nil {
			log.Printf("ошибка отправки сообщения в Рокет пользователю %s - %s: %v", slot.Student, message, err)
		}
	}
}
