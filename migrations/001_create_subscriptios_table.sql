--Создаём таблицу для подписок
CREATE TABLE IF NOT EXISTS subscriptions (
    id UUID PRIMARY KEY,                                           --Универсальный ID подписки
    service_name VARCHAR(255) NOT NULL,                            --Название сервиса
    price INTEGER NOT NULL CHECK (price > 0),                      --Цена (должна быть больше 0)
    user_id UUID NOT NULL,                                         --ID пользователя
    start_date VARCHAR(7) NOT NULL,                                --Дата начала (ММ-ГГГГ)
    end_date VARCHAR(7),                                           --Дата окончания (может быть пустой)
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP, --Когда создали
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP  --Когда обновили
);

--Создаём индексы для быстрого поиска
CREATE INDEX idx_subscriptions_user_id ON subscriptions(user_id);
CREATE INDEX idx_subscriptions_service_name ON subscriptions(service_name);
CREATE INDEX idx_subscriptions_start_date ON subscriptions(start_date);