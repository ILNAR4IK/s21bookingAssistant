package collector

import (
	"booking-manager/internal/models"
	"booking-manager/internal/pb/collector"
	"context"
	"log"
	"strconv"
)

type S21Collector struct {
	collectorClient collector.CollectorServiceClient
}

func NewCollector(client collector.CollectorServiceClient) *S21Collector {
	return &S21Collector{collectorClient: client}
}

func (c S21Collector) UpdateProjects(ctx context.Context, schoolLogin string) ([]models.AvailableProject, error) {
	log.Printf("запущен S21Collector UpdateProjects для: %s", schoolLogin)
	var projects []models.AvailableProject
	tasks, err := c.collectorClient.UpdateTasks(ctx, &collector.CalendarRequest{
		SchoolLogin: schoolLogin,
	})

	if err != nil {
		log.Printf("ошибка S21Collector UpdateProjects для %s: %v", schoolLogin, err)
		return nil, err
	}
	if len(tasks.Task) == 0 {
		log.Printf("ноль S21Collector UpdateProjects для %s", schoolLogin)
		return projects, nil
	}

	for _, v := range tasks.Task {
		count, _ := strconv.Atoi(v.AvailableSlots)
		id, _ := strconv.Atoi(v.ProjectId)
		projects = append(projects, models.AvailableProject{
			SchoolLogin: schoolLogin,
			ProjectName: v.ProjectName,
			SlotsCount:  count,
			ClosestSlot: v.ClosestSlotTime.AsTime(),
			ProjectId:   int64(id),
		})
	}

	return projects, nil
}

func (c S21Collector) UpdateRegistrations(ctx context.Context, schoolLogin string) ([]models.ActiveRegistration, error) {
	log.Printf("запущен S21Collector UpdateRegistrations для: %s", schoolLogin)

	var registrations []models.ActiveRegistration
	reviews, err := c.collectorClient.UpdateReviews(ctx, &collector.CalendarRequest{
		SchoolLogin: schoolLogin,
	})

	if err != nil {
		log.Printf("ошибка S21Collector UpdateRegistrations для %s: %v", schoolLogin, err)
		return nil, err
	}
	if len(reviews.Review) == 0 {
		log.Printf("ноль S21Collector UpdateRegistrations для %s", schoolLogin)
		return registrations, nil
	}

	for _, v := range reviews.Review {
		id, _ := strconv.Atoi(v.TaskId)
		registrations = append(registrations, models.ActiveRegistration{
			ProjectName:   v.TaskName,
			StartTime:     v.SlotTime.AsTime(),
			ReviewerLogin: v.UserUnderReview,
			ProjectId:     int64(id),
		})
	}

	return registrations, nil
}
