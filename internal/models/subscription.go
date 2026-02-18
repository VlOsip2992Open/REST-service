package models

import (
	"time"

	"github.com/google/uuid"
)

// Структура, описывающая одну подписку
type Subscription struct {
	ID          uuid.UUID `json:"id" db:"id"`                     //Уникальный номер подписки
	ServiceName string    `json:"service_name" db:"service_name"` //Название сервиса(Яндекс.Плюс)
	Price       int       `json:"price" db:"price"`               //Цена в рублях
	UserID      uuid.UUID `json:"user_id" db:"user_id"`           //ID пользователя
	StartDate   string    `json:"start_date" db:"start_date"`     //Дата начала (07-2025)
	EndDate     *string   `json:"end_date" db:"end_date"`         //Дата окончания (может быть пустой)
	CreatedAt   time.Time `json:"created_at" db:"created_at"`     //Когда создали запись
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`     //Когда обновили запись
}

// Для фильтрации при поиске
type SubscriptionFilter struct {
	UserID      *uuid.UUID //ID пользователя (может не быть)
	ServiceName *string    //Название сервиса (может не быть)
	StartDate   *string    //Дата начала периода
	EndDate     *string    //Дата окончания периода
}
