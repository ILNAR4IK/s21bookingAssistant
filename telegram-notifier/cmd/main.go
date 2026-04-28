package main

import (
	"context"
	"database/sql"
	_ "github.com/lib/pq"
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"log"
	"net"
	"os"
	gprc_server "telegram-notifier/internal/delivery/grpc"
	"telegram-notifier/internal/delivery/telegram"
	"telegram-notifier/internal/pb/booking"
	col_pb "telegram-notifier/internal/pb/collector"
	pb "telegram-notifier/internal/pb/notifier"
	"telegram-notifier/internal/repository"
	"telegram-notifier/internal/service"
)

func main() {
	dbURL := os.Getenv("DB_URL")
	botToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	collectorAddr := os.Getenv("COLLECTOR_ADDR")
	managerAddr := os.Getenv("BOOKING_MANAGER_ADDR")
	gprcPort := os.Getenv("GRPC_PORT")

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Database connection error: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("cannot ping database: %v", err)
	}

	query, err := os.ReadFile("database/database_up.sql")
	if err != nil {
		log.Fatalf("Ошибка чтения SQL файла: %v", err)
	}

	_, err = db.Exec(string(query))
	if err != nil {
		log.Fatalf("Ошибка наката схемы: %v", err)
	}

	log.Println("Схема базы данных проверена/обновлена")

	connColl, err := grpc.NewClient(collectorAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Error connecting to Collector: %v", err)
	}
	defer connColl.Close()
	collClient := col_pb.NewCollectorServiceClient(connColl)

	connMng, err := grpc.NewClient(managerAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Error connecting to Manager: %v", err)
	}
	defer connMng.Close()
	managerClient := booking.NewBookingServiceClient(connMng)

	repo := repository.NewPostgresRepository(db)
	bot, err := telego.NewBot(botToken)
	if err != nil {
		log.Fatalf("Error Bot initializing: %v ", err)
	}

	srv := service.NewService(repo, bot, collClient, managerClient)

	go func() {
		lis, err := net.Listen("tcp", gprcPort)
		if err != nil {
			log.Fatalf("GPTC Port allocation error: %v", err)
		}
		s := grpc.NewServer()
		pb.RegisterNotifierServiceServer(s, gprc_server.NewNotifierGRPCServer(srv))
		log.Printf("Notifier gRPC server on %s", gprcPort)
		if err := s.Serve(lis); err != nil {
			log.Fatalf("GRPC Error: %v", err)
		}
	}()

	updates, _ := bot.UpdatesViaLongPolling(context.Background(), nil)
	botHandler, _ := th.NewBotHandler(bot, updates)

	tgDelivery := telegram.NewBotHandler(bot, srv)
	tgDelivery.Init(botHandler)

	log.Println("Telegram Notifier successfully started")

	botHandler.Start()
}
