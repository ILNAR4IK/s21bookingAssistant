package repository

import (
	"context"
	"database/sql"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{
		db: db,
	}
}

func (r *PostgresRepository) SaveChatID(ctx context.Context, chatID int64) error {
	query := `INSERT INTO user_chats (tg_chat_id, updated_at) 
			VALUES ($1, NOW()) 
			ON CONFLICT (tg_chat_id) 
			DO UPDATE SET updated_at = EXCLUDED.updated_at
			`
	_, err := r.db.ExecContext(ctx, query, chatID)
	return err
}
func (r *PostgresRepository) GetChatID(ctx context.Context, schoolLogin string) (int64, error) {
	var chatID int64
	query := `SELECT tg_chat_id FROM user_chats WHERE school_login = $1`
	err := r.db.QueryRowContext(ctx, query, schoolLogin).Scan(&chatID)
	if err != nil {
		return 0, err
	}
	return chatID, nil
}

// для машины состояний
func (r *PostgresRepository) GetStep(ctx context.Context, chatID int64) (string, error) {
	var step string
	query := `SELECT step FROM user_chats WHERE tg_chat_id = $1`
	err := r.db.QueryRowContext(ctx, query, chatID).Scan(&step)
	if err == sql.ErrNoRows {
		return "START", nil
	}
	return step, err
}
func (r *PostgresRepository) UpdateStep(ctx context.Context, chatID int64, step string) error {
	query := ` INSERT INTO user_chats (tg_chat_id, step) 
 				VALUES ($1, $2)
 				ON CONFLICT (tg_chat_id) DO UPDATE SET step = EXCLUDED.step`
	_, err := r.db.ExecContext(ctx, query, chatID, step)
	return err
}
func (r *PostgresRepository) UpdateLogin(ctx context.Context, chatID int64, login string) error {
	query := `INSERT INTO user_chats (tg_chat_id, school_login)
				VALUES ($1, $2)
				ON CONFLICT (tg_chat_id) DO UPDATE SET school_login = EXCLUDED.school_login`
	_, err := r.db.ExecContext(ctx, query, chatID, login)
	return err
}
func (r *PostgresRepository) GetLoginByChatID(ctx context.Context, chatID int64) (string, error) {
	var login string
	query := `SELECT school_login
						FROM user_chats
            WHERE tg_chat_id = $1`
	err := r.db.QueryRowContext(ctx, query, chatID).Scan(&login)
	return login, err
}
