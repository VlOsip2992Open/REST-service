package handlers

import (
	"REST-service/internal/models"
	"REST-service/internal/repository"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

// SubscriptionHandler - это структура, которая обрабатывает HTTP запросы
type SubscriptionHandler struct {
	repo *repository.PostgresRepository //Репозиторий для работы с БД
	log  *logrus.Logger                 //Логгер
}

// NewSubscriptionHandler создаёт новый обработчик
func NewSubscriptionHandler(repo *repository.PostgresRepository, log *logrus.Logger) *SubscriptionHandler {
	return &SubscriptionHandler{repo: repo, log: log}
}

// Craete обрабатывает POST запрос на создание подписки
func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
	//1.Читаем JSON из тела запроса
	var sub models.Subscription
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		h.log.WithError(err).Error("Неверный формат запроса")
		http.Error(w, "Неверный формат запроса", http.StatusBadRequest)
		return
	}

	// === НОВАЯ ОТЛАДКА ДЛЯ ПРОВЕРКИ КОДИРОВКИ ===
	h.log.WithFields(logrus.Fields{
		"raw_service_name":   sub.ServiceName,
		"service_name_bytes": fmt.Sprintf("%v", []byte(sub.ServiceName)),
		"service_name_len":   len(sub.ServiceName),
	}).Warn("=== КОДИРОВКА: service_name ===")
	// ==========================================

	// ДЕТАЛЬНАЯ ОТЛАДКА: выводим каждое поле
	h.log.WithFields(logrus.Fields{
		"service_name":       sub.ServiceName,
		"service_name_empty": sub.ServiceName == "",
		"price":              sub.Price,
		"price_valid":        sub.Price > 0,
		"user_id":            sub.UserID,
		"user_id_nil":        sub.UserID == uuid.Nil,
		"start_date":         sub.StartDate,
		"start_date_empty":   sub.StartDate == "",
	}).Info("Проверка полученных данных")

	// ДЕТАЛЬНАЯ ОТЛАДКА UUID (добавьте этот блок)
	h.log.WithFields(logrus.Fields{
		"user_id_string":  fmt.Sprintf("%v", sub.UserID),
		"user_id_bytes":   fmt.Sprintf("%x", sub.UserID),
		"user_id_is_nil":  sub.UserID == uuid.Nil,
		"user_id_version": sub.UserID.Version(),
		"user_id_variant": sub.UserID.Variant(),
	}).Warn("UUID debug info")

	// 2. Проверяем каждое поле отдельно
	if sub.ServiceName == "" {
		h.log.Warn("Ошибка: service_name пустое")
		http.Error(w, "service_name не может быть пустым", http.StatusBadRequest)
		return
	}
	if sub.Price <= 0 {
		h.log.Warn("Ошибка: price должно быть > 0")
		http.Error(w, "price должно быть больше 0", http.StatusBadRequest)
		return
	}
	if sub.UserID == uuid.Nil {
		h.log.Warn("Ошибка: user_id невалидный")
		http.Error(w, "user_id должен быть валидным UUID", http.StatusBadRequest)
		return
	}
	if sub.StartDate == "" {
		h.log.Warn("Ошибка: start_date пустое")
		http.Error(w, "start_date не может быть пустым", http.StatusBadRequest)
		return
	}

	//3.Если все проверки пройдены, сохраняем в базу данных
	h.log.Info("Все проверки пройдены, создаем подписку")
	if err := h.repo.Create(&sub); err != nil {
		h.log.WithError(err).Error("Ошибка при создании подписки")
		http.Error(w, "Ошибка при создании подписки", http.StatusInternalServerError)
		return
	}

	//4.Отправляем ответ
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(sub)
}

// GetByID обрабатывает GET запрос на получение одной подписки
func (h *SubscriptionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	//1.Получаем ID из URL (например, /api/subscriptions/123)
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Неверный формат ID", http.StatusBadRequest)
		return
	}

	//2.Ищем в базе
	sub, err := h.repo.GetByID(id)
	if err != nil {
		http.Error(w, "Ошибка при поиске", http.StatusInternalServerError)
		return
	}
	if sub == nil {
		http.Error(w, "Подписка не найдена", http.StatusNotFound)
		return
	}

	//3.Отправялем ответ
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sub)
}

// List обрабатывает GET запрос на получение списка подписок
func (h *SubscriptionHandler) List(w http.ResponseWriter, r *http.Request) {
	//1.Получаем параметры пагинации из URL
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	if limit <= 0 {
		limit = 10 //По умолчанию 10 записей
	}
	if offset < 0 {
		offset = 0
	}

	//2.Получаем список из базы
	subscriptions, err := h.repo.List(limit, offset)
	if err != nil {
		http.Error(w, "Ошибка при получении списка", http.StatusInternalServerError)
		return
	}

	//3.Отправляем ответ
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(subscriptions)
}

// GetTotalCost обрабатывает запрос на подсчёт стоимости
func (h *SubscriptionHandler) GetTotalCost(w http.ResponseWriter, r *http.Request) {
	//1.Собираем фильтры из параметров запроса
	filter := models.SubscriptionFilter{}

	if userID := r.URL.Query().Get("user_id"); userID != "" {
		id, _ := uuid.Parse(userID)
		filter.UserID = &id
	}

	if serviceName := r.URL.Query().Get("service_name"); serviceName != "" {
		filter.ServiceName = &serviceName
	}

	if startDate := r.URL.Query().Get("start_date"); startDate != "" {
		filter.StartDate = &startDate
	}

	if endDate := r.URL.Query().Get("end_date"); endDate != "" {
		filter.EndDate = &endDate
	}

	//2.Считаем стоимость
	total, err := h.repo.GetTotalCost(filter)
	if err != nil {
		http.Error(w, "Ошибка при подсчёте", http.StatusInternalServerError)
		return
	}

	//3.Отправляем ответ
	response := map[string]int{"total_cost": total}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// Update обрабатывает PUT запрос на обновление
func (h *SubscriptionHandler) Update(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Неверный ID", http.StatusBadRequest)
		return
	}

	var sub models.Subscription
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		http.Error(w, "Неверный формат", http.StatusBadRequest)
		return
	}
	sub.ID = id

	if err := h.repo.Update(&sub); err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Подписка не найдена", http.StatusNotFound)
			return
		}
		http.Error(w, "Ошибка обновления", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sub)
}

// Delete обрабатывает DELETE запрос
func (h *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		http.Error(w, "Неверный ID", http.StatusBadRequest)
		return
	}

	if err := h.repo.Delete(id); err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Подписка не найдена", http.StatusNotFound)
			return
		}
		http.Error(w, "Ошибка удаления", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
