package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"rocket-bridge/internal/models"
	"time"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) SaveMessage(ctx context.Context, receiver string, message string) error {
	query := `INSERT INTO rocket_chats (receiver, message, sent_at)
    			VALUES ($1, $2, NOW())`
	_, err := r.db.ExecContext(ctx, query, receiver, message)
	return err
}

func (r *PostgresRepository) GetToken(ctx context.Context) (models.AuthData, error) {
	var authData models.AuthData
	query := `SELECT token, user_id
						FROM auth_tokens
						WHERE login = $1`
	err := r.db.QueryRowContext(ctx, query, os.Getenv("ROCKET_LOGIN")).Scan(&authData.AuthToken, &authData.UserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Printf("ошибка получения Token для рокет юзера")
		}
		log.Printf("ошибка db.QueryRowContext.Scan: %v", err)
	}
	return authData, nil
}

func (r *PostgresRepository) SaveToken(ctx context.Context, user string, userID string, authToken string) error {
	query := ` INSERT INTO auth_tokens (login, user_id, token, updated_at)
 						VALUES ($1, $2, $3, $4)
						ON CONFLICT (login)
 						DO UPDATE SET
									user_id = EXCLUDED.user_id,
									token = EXCLUDED.token,
									updated_at = EXCLUDED.updated_at`
	_, err := r.db.ExecContext(ctx, query, user, userID, authToken, time.Now())
	if err != nil {
		return fmt.Errorf("ошибка выполнения вставки в базу токенов: %v", err)
	}
	return nil
}
