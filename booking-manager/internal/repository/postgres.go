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

	query := `SELECT tg_name, autoresponder_enables
						FROM user_state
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

	query := `INSERT INTO review_slots (school_login, user_under_review, task_name, task_id, slot_time)
						VALUES ($1, $2, $3, $4, $5)`
	_, err := r.db.ExecContext(ctx, query, slot.Reviewer, slot.Student, slot.Project, slot.ProjectID, slot.Time)
	if err != nil {
		return fmt.Errorf("ошибка обращения к базе данных: %v", err)
	}

	return nil
}
