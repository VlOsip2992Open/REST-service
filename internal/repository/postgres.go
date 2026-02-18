package repository

import (
	"REST-service/internal/models"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	_ "github.com/lib/pq"
)

// PostgresRepository - это структура,которая умеет работать с PostgreSQL
type PostgresRepository struct {
	db  *sql.DB        //Соединение с БД
	log *logrus.Logger //Логгер для записи событий
}

// NewPostgresRepository создаёт новое соединение с БД
func NewPostgresRepository(connStr string, log *logrus.Logger) (*PostgresRepository, error) {
	//Открываем соединение
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("не могу открыть БД: %w", err)
	}

	//Проверяем, работает ли соединение
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("не могу подключиться к БД: %w", err)
	}

	//Настраиваем пул соединений
	db.SetMaxOpenConns(25)                 //максимум 25 соединений одновременно
	db.SetMaxIdleConns(5)                  //5 соединений в запасе
	db.SetConnMaxLifetime(5 * time.Minute) //каждые 5 минут обновлять соединения

	return &PostgresRepository{db: db, log: log}, nil
}

// Close закрывает соединение с базой данных
func (r *PostgresRepository) Close() error {
	if r.db == nil {
		return nil
	}
	return r.db.Close()
}

// Create сохраняет новую подписку в БД
func (r *PostgresRepository) Create(sub *models.Subscription) error {
	//Генерируем новый UUID для подписки
	sub.ID = uuid.New()
	sub.CreatedAt = time.Now()
	sub.UpdatedAt = time.Now()

	//SQL запрос на вставку данных
	query := `
	    INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`

	//Выполняем запрос
	_, err := r.db.Exec(query,
		sub.ID, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate, sub.CreatedAt, sub.UpdatedAt)

	if err != nil {
		r.log.WithError(err).Error("Не удалось создать подписку")
		return err
	}

	r.log.WithField("id", sub.ID).Info("Подписка создана")
	return nil
}

// GetByID находит подписку по её ID
func (r *PostgresRepository) GetByID(id uuid.UUID) (*models.Subscription, error) {
	var sub models.Subscription

	query := `SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
	          FROM subscriptions WHERE id = $1`

	//Выполняем запрос и сканируем результат в переменную sub
	err := r.db.QueryRow(query, id).Scan(
		&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID, &sub.StartDate, &sub.EndDate, &sub.CreatedAt, &sub.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil //Подписка не найдена
	}
	if err != nil {
		r.log.WithError(err).Error("Ошибка при поиске подписки")
		return nil, err
	}

	return &sub, nil
}

// List возвращает список подписок с пагинацией
func (r *PostgresRepository) List(limit, offset int) ([]models.Subscription, error) {
	query := `SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
	          FROM subscriptions ORDER BY created_at DESC LIMIT $1 OFFSET $2`

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close() //Обязательно закрываем rows когда закончим

	var subscriptions []models.Subscription
	for rows.Next() {
		var sub models.Subscription
		err := rows.Scan(&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID, &sub.StartDate, &sub.EndDate, &sub.CreatedAt, &sub.UpdatedAt)
		if err != nil {
			return nil, err
		}
		subscriptions = append(subscriptions, sub)
	}

	return subscriptions, nil
}

// GetTotalCost считает общую стоимость подписки с фильтрацией
func (r *PostgresRepository) GetTotalCost(filter models.SubscriptionFilter) (int, error) {
	//Начинаем строить запрос
	query := `SELECT COALESCE(SUM(price), 0) FROM subscriptions WHERE 1=1`
	var args []interface{}
	argCount := 1

	//Добавляем фильтр по user_id если он есть
	if filter.UserID != nil {
		query += fmt.Sprintf(" AND user_id = $%d", argCount)
		args = append(args, *filter.UserID)
		argCount++
	}

	//Добавляем фильтр по service_name если он есть
	if filter.ServiceName != nil {
		query += fmt.Sprintf(" AND service_name = $%d", argCount)
		args = append(args, *filter.ServiceName)
		argCount++
	}

	//Добавляем фильтр по датам если они есть
	if filter.StartDate != nil && filter.EndDate != nil {
		query += fmt.Sprintf(" AND start_date BETWEEN $%d AND $%d", argCount, argCount+1)
		args = append(args, *filter.StartDate, *filter.EndDate)
	}

	var total int
	err := r.db.QueryRow(query, args...).Scan(&total)
	if err != nil {
		return 0, err
	}

	return total, nil
}

// Update обновляет существующую подписку
func (r *PostgresRepository) Update(sub *models.Subscription) error {
	sub.UpdatedAt = time.Now()

	query := `
	    UPDATE subscriptions
		SET service_name = $1, price = $2, user_id = $3, start_date = $4, end_date = $5, updated_at = $6
		WHERE id = $7
		`

	result, err := r.db.Exec(query, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate, sub.UpdatedAt, sub.ID)

	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return sql.ErrNoRows //Подписка не найдена
	}

	return nil
}

// Delete удаляет подписку по ID
func (r *PostgresRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM subscriptions WHERE id = $1`
	result, err := r.db.Exec(query, id)

	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
