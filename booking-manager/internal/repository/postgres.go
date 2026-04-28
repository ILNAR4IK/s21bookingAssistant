package repository

import (
	"booking-manager/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) GetSoonSlots(ctx context.Context) ([]models.SoonSlot, error) {
	timeNow := time.Now().Add(1005&time.Minute + 15*time.Second)
	var slots []models.SoonSlot

	query := `SELECT school_login, user_under_review, task_name
						FROM review_slots
						WHERE slot_time < $1`

	rows, err := r.db.QueryContext(ctx, query, timeNow)
	if err != nil {
		log.Printf("ошибка обращения к базе данных: %v", err)
		return nil, fmt.Errorf("ошибка обращения к базе данных: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var soonSlot models.SoonSlot
		if err := rows.Scan(&soonSlot.Reviewer, &soonSlot.Student, &soonSlot.Project); err != nil {
			log.Printf("ошибка мапинга данных из базы данных: %v", err)
			continue
		}
		slots = append(slots, soonSlot)
	}
	return slots, nil
}

func (r *PostgresRepository) GetState(ctx context.Context, reviewer string) (models.StudentState, error) {
	var state models.StudentState

	query := `SELECT
    					tg_name,
    					autoresponder_enabled
						FROM user_settings
						WHERE school_login=$1`
	err := r.db.QueryRowContext(ctx, query, reviewer).Scan(&state.TgName, &state.AutoResponderState)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Printf("ошибка получения State для %s: %v", reviewer, err)
			return models.StudentState{}, nil
		}
		log.Printf("ошибка db.QueryRowContext.Scan для %s: %v", reviewer, err)
		return models.StudentState{}, err
	}
	return state, nil
}

func (r *PostgresRepository) Addlots(ctx context.Context, slot models.SoonSlot) error {

	query := `INSERT INTO
    review_slots (
                  school_login,
                  user_under_review,
                  task_name,
                  task_id,
                  slot_time)
						VALUES ($1, $2, $3, $4, $5)`
	_, err := r.db.ExecContext(ctx, query, slot.Reviewer, slot.Student, slot.Project, slot.ProjectID, slot.Time)
	if err != nil {
		return fmt.Errorf("ошибка обращения к базе данных: %v", err)
	}

	return nil
}

func (r *PostgresRepository) GetUsers() ([]string, error) {
	var users []string

	query := `
				select school_login
				from user_settings
`
	rows, err := r.db.Query(query)
	if err != nil {
		fmt.Printf("ошибка db query getUsers :%v", err)
		return nil, err
	}
	for rows.Next() {
		var user string
		rows.Scan(&user)
		users = append(users, user)
	}
	return users, nil
}

func (r *PostgresRepository) SaveProjects(projects []models.AvailableProject) error {
	query := `insert into booking_tasks(
											school_login,
											available_slots,
											closest_slot_time,
											project_id,
											project_name)
				values ($1, $2, $3, $4, $5)`
	for _, p := range projects {
		_, err := r.db.Exec(query,
			p.SchoolLogin,
			p.SlotsCount,
			p.ClosestSlot,
			p.ProjectId,
			p.ProjectName)
		if err != nil {
			fmt.Printf("error db.exec query %s:%v", query, err)
			return err
		}
	}
	return nil
}

func (r *PostgresRepository) SaveRegistrations(slots []models.ActiveRegistration) error {
	query := `insert into review_slots(
                         task_name,
                         school_login,
                         user_under_review,
                         slot_time,
                         updated_at)
				values ($1, $2, $3, $4, now())`

	for _, s := range slots {
		_, err := r.db.Exec(query,
			s.ProjectName,
			s.SchoolLogin,
			s.ReviewerLogin,
			s.StartTime,
		)
		if err != nil {
			fmt.Printf("error db.exec query %s:%v", query, err)
			return err
		}
	}
	return nil
}

func (r PostgresRepository) DeleteRegistrations() error {
	query := `delete
    from review_slots
`
	_, err := r.db.Exec(query)
	if err != nil {
		fmt.Printf("error deleting review_slots: %v", err)
		return err
	}
	return nil
}

func (r PostgresRepository) DeleteProjects() error {
	query := `delete
    from booking_tasks
`
	_, err := r.db.Exec(query)
	if err != nil {
		fmt.Printf("error deleting booking_tasks: %v", err)
		return err
	}
	return nil
}
