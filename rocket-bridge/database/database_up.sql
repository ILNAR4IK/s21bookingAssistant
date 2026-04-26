CREATE TABLE IF NOT EXISTS rocket_chats (
    message_id SERIAL PRIMARY KEY,
    receiver VARCHAR(255),
    message TEXT,
    sent_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS auth_tokens (
    login VARCHAR(50) PRIMARY KEY,
    user_id TEXT NOT NULL,
    token TEXT NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
)