package main

import (
	coll "booking-manager/internal/collector"
	book_pb "booking-manager/internal/pb/booking"
	"booking-manager/internal/pb/collector"
	not_pb "booking-manager/internal/pb/notifier"
	"booking-manager/internal/pb/rocket"
	"booking-manager/internal/repository"
	"booking-manager/internal/schoolNotifier"
	"booking-manager/internal/server"
	"booking-manager/internal/usecase"
	"context"
	"database/sql"
	"fmt"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func initDB(dbURL string) *sql.DB {
	// PostgreSQL
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Не удалось подключиться к БД: %v", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatalf("БД недоступна: %v", err)
	}
	fmt.Println("Успещное подключение к PostgreSql")

	query, err := os.ReadFile("database/database_up.sql")
	if err != nil {
		log.Fatalf("Ошибка чтения SQL файла: %v", err)
	}

	_, err = db.Exec(string(query))
	if err != nil {
		log.Fatalf("Ошибка наката схемы: %v", err)
	}

	log.Println("Схема базы данных проверена/обновлена")
	return db
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	_ = godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	grpcPort := os.Getenv("GRPC_PORT")
	db := initDB(dbURL)
	defer db.Close()
	repo := repository.NewPostgresRepository(db)

	//Открываем GPRC порт на прием
	lis, err := net.Listen("tcp", grpcPort)
	if err != nil {
		log.Fatalf("Не удалось открыть порт %s: %v", grpcPort, err)
	}

	// Создаем клиент для отправки сообщений
	grpcServer := grpc.NewServer()
	notifConn, err := grpc.NewClient(os.Getenv("NOTIFIER_ADDR"), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Не удается связаться с Нотифаером %v", err)
	}
	log.Printf("Стучимся в Нотифаер по %s", os.Getenv("NOTIFIER_ADDR"))
	defer notifConn.Close()

	rocketAdr := os.Getenv("ROCKET_ADDR")
	rocketConn, err := grpc.NewClient(rocketAdr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Не удается связаться с Рокет Нотифаером %v", err)
	}
	log.Printf("Стучимся в Рокет через порт %s", os.Getenv("ROCKET_ADDR"))
	defer rocketConn.Close()

	collectorAdr := os.Getenv("COLLECTOR_ADDR")
	collectorConn, err := grpc.NewClient(collectorAdr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Не удается связаться с Рокет Нотифаером %v", err)
	}
	log.Printf("Стучимся в Рокет через порт %s", os.Getenv("ROCKET_ADDR"))
	defer rocketConn.Close()

	notifClient := not_pb.NewNotifierServiceClient(notifConn)
	rocketClient := rocket.NewRocketServiceClient(rocketConn)
	collectorClient := collector.NewCollectorServiceClient(collectorConn)
	bookingSrv := server.NewBookingServer(db, notifClient, rocketClient, collectorClient)
	book_pb.RegisterBookingServiceServer(grpcServer, bookingSrv)

	schoolNot := schoolNotifier.NewRocketNotifier(rocketClient)
	coll := coll.NewCollector(collectorClient)
	uc := usecase.NewBooking(repo, schoolNot, coll)

	// запуск SoonSlotsManager для проверки ближайших проверок и уведомления через рокет
	go uc.SoonSlotsManager(ctx)

	reflection.Register(grpcServer)

	fmt.Printf("Booking manager запущен на порту %s\n", grpcPort)

	// прогрев базы при входе
	log.Print("начат прогрев базы  booking manager")
	uc.UpdateTables(ctx)
	log.Print(" завершен прогрев базы  booking manager")

	go func() {
		min, _ := time.ParseDuration(os.Getenv("INTERVAL"))
		log.Printf("запущена горутина с таймеров в %s", min)
		interval := min
		now := time.Now()
		nextTick := now.Truncate(interval).Add(interval).Add(time.Minute)
		diff := time.Until(nextTick)
		timer := time.NewTimer(diff)
		select {
		case <-timer.C:
			// обновление базы данных каждые interval минут
			go uc.UpdateTables(ctx)

		}

		go uc.UpdateTables(ctx)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for range ticker.C {
			go uc.UpdateTables(ctx)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("Ошибка при запуске GRPC сервера: %v", err)
		}
	}()

	<-stop
	log.Println("Завершение работы... ")
	cancel()

	grpcServer.GracefulStop()
	log.Println("Приложение успешно остановлено")
}
