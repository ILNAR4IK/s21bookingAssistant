DO $$
    BEGIN
        IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'task_status') THEN
            CREATE TYPE task_status AS ENUM (
                'WAITING_FOR_USER',
                'HUNTING',
                'SUCCESS',
                'FAILED',
                'CANCELED'
            );
    END IF;
END $$;


--таблица с глобальным состоянием пользователя
CREATE TABLE IF NOT EXISTS user_settings (
    user_id UUID PRIMARY KEY DEFAULT gen_random_uuid(), -- айдишник юзера в базе
    school_login VARCHAR(50) UNIQUE, -- ник в школе21
    tg_name VARCHAR(50), -- ник в тг для контакта
    autoresponder_enabled BOOLEAN, -- включен ли автоответчик
    token_valid boolean -- валидность токена
);

-- Список проектов юзера с мета информацией
CREATE TABLE IF NOT EXISTS booking_tasks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(), -- айдишник таски
    school_login VARCHAR(50) UNIQUE, -- ник в школе21
    available_slots INTEGER, --  количество доступных слотов на помент последнего обновления
    closest_slot_time TIMESTAMP WITH TIME ZONE, -- ближаыйший слот
    project_id VARCHAR(255) NOT NULL, -- числовой айдишник проекта
    project_name VARCHAR(255), -- имя проекта
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- таблица с записями на проверку к пользователю
CREATE TABLE IF NOT EXISTS review_slots (
    task_id VARCHAR(255) PRIMARY KEY, -- цифровой айдишник таски для пользователя
    task_name VARCHAR(255),
    school_login VARCHAR(50),  --кто проверяет
    user_under_review VARCHAR(50), -- кого проверяют
    slot_time TIMESTAMP WITH TIME ZONE, -- время слота
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

