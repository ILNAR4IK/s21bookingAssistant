package main

import (
	"database/sql"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"log"
	"net"
	"os"
	"s21-collector/internal/auth"
	grpc2 "s21-collector/internal/delivery/grpc"
	bookingpb "s21-collector/internal/pb/booking"
	collectorpb "s21-collector/internal/pb/collector"
	"s21-collector/internal/usecase"
	"time"
)

func main() {
	db, err := sql.Open("postgres", os.Getenv("DB_URL"))
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)

	}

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

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	log.Println("Открыли порт 50051")

	conn, err := grpc.NewClient(os.Getenv("BOOKING_MANAGER_ADDR"), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to connect to booking-manager: %v", err)
	}
	log.Println("gRPC Connection to Booking manager :50051")
	defer conn.Close()

	bmClient := bookingpb.NewBookingServiceClient(conn)
	log.Println("S21Collection started, starting Watcher loop... ")

	grpcServer := grpc.NewServer()
	serverInstance := &grpc2.CollectorServer{
		Db:       db,
		Auth:     auth.NewAuthClient(),
		BmClient: bmClient,
	}
	bookingpb.RegisterBookingServiceServer(grpcServer, serverInstance)
	collectorpb.RegisterCollectorServiceServer(grpcServer, serverInstance)
	log.Println("Collector and GRPC server is running on :50051")

	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("failed to server GRPC: %v", err)
		}
	}()

	min, err := time.ParseDuration(os.Getenv("INTERVAL"))
	interval := min
	now := time.Now()
	nextTick := now.Truncate(interval).Add(interval).Add(time.Minute)
	diff := time.Until(nextTick)
	timer := time.NewTimer(diff)
	select {
	case <-timer.C:
		go usecase.RunWatcher(db, bmClient)
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		go usecase.RunWatcher(db, bmClient)
	}
}
