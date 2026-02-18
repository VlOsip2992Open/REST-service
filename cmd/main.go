package main

import (
	"REST-service/internal/config"
	"REST-service/internal/handlers"
	"REST-service/internal/repository"
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
	"github.com/sirupsen/logrus"
)

func main() {
	//1.Настраиваем логгер (чтобы всё записывалось)
	log := logrus.New()
	log.SetFormatter(&logrus.JSONFormatter{})
	log.SetOutput(os.Stdout)

	log.Info("Запускаем сервис подписок...")

	//2.Загружаем настройки
	cfg := config.LoadConfig()
	log.WithField("port", cfg.ServerPort).Info("Настройки загружены")

	//3.Подключаемся к базе данных
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode)

	repo, err := repository.NewPostgresRepository(connStr, log)
	if err != nil {
		log.WithError(err).Fatal("Не могу подключиться к БД")
	}
	defer closeRepo(repo, log)

	log.Info("Подключились к базе данных")

	//4.Создаём обработчики
	subHandler := handlers.NewSubscriptionHandler(repo, log)

	//5.Настраиваем маршруты (какой URL что делает)
	router := mux.NewRouter()

	//Подсчёт стоимости
	router.HandleFunc("/api/subscriptions/total-cost", subHandler.GetTotalCost).Methods("GET")

	//CRUD операции
	router.HandleFunc("/api/subscriptions", subHandler.Create).Methods("POST")
	router.HandleFunc("/api/subscriptions", subHandler.List).Methods("GET")
	router.HandleFunc("/api/subscriptions/{id:[a-fA-F0-9-]+}", subHandler.GetByID).Methods("GET")
	router.HandleFunc("/api/subscriptions/{id:[a-fA-F0-9-]+}", subHandler.Update).Methods("PUT")
	router.HandleFunc("/api/subscriptions/{id:[a-fA-F0-9-]+}", subHandler.Delete).Methods("DELETE")

	//6.Настраиваем CORS (чтобы другие сайты могли к нам обращаться)
	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE"},
		AllowedHeaders: []string{"Content-Type"},
	})

	//7.Запускаем сервер
	srv := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      c.Handler(router),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	//Запускаем в отдельной горутине (чтобы не блокировать main)
	go func() {
		log.Infof("Сервер запущен на порту %s", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.WithError(err).Fatal("Сервер упал")
		}
	}()

	//8.Ждём сигнала остановки (Ctrl+C)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Останавливаем сервер...")

	//Даём время завершить текущие запросы
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.WithError(err).Fatal("Сервер остановлен принудительно")
	}

	log.Info("Сервер остановлен")
}

// Вспомогательная функция для закрытия БД
func closeRepo(repo *repository.PostgresRepository, log *logrus.Logger) {
	if repo == nil {
		return
	}
	if err := repo.Close(); err != nil {
		log.WithError(err).Error("Ошибка при закрытии БД")
	}
}
