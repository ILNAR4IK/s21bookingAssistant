
CREATE TABLE IF NOT EXISTS user_tokens  (
    school_login VARCHAR(50) PRIMARY KEY,
    token_id TEXT NOT NULL,
    school_id TEXT NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);


CREATE TABLE IF NOT EXISTS event_cache  (
    event_id VARCHAR(255) PRIMARY KEY,
    school_login VARCHAR(50),
    last_status VARCHAR(50),
    notified_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS review_slots  (
    task_id VARCHAR(255) PRIMARY KEY,
    school_login VARCHAR(50),
    last_status VARCHAR(50),
    notified_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);