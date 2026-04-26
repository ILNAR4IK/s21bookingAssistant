package main

import (
	"database/sql"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
	"log"
	"net"
	"os"
	"rocket-bridge/internal/pb/booking"
	rocket_bp "rocket-bridge/internal/pb/rocket"
	"rocket-bridge/internal/repository"
	"rocket-bridge/internal/rocket"
	"rocket-bridge/internal/server"
	"rocket-bridge/internal/service"
)

func main() {
	dbURL := os.Getenv("DB_URL")
	rocketLogin := os.Getenv("ROCKET_LOGIN")
	rocketPass := os.Getenv("ROCKET_PASSWORD")
	rocketURL := os.Getenv("ROCKET_BASE_URL")
	managerAddr := os.Getenv("BOOKING_MANAGER_ADDR")
	grpcPort := os.Getenv("GRPC_PORT")

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Database connection error: %v", err)

	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatalf("Error ping database: %v", err)
	}

	conn, err := grpc.NewClient(managerAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Error connecting to BookingManager: %v", err)
	}
	defer conn.Close()
	managerClient := booking.NewBookingServiceClient(conn)

	repo := repository.NewPostgresRepository(db)
	client := rocket.NewtClient(rocketLogin, rocketPass, rocketURL)

	rokService := service.NewService(repo, client, managerClient)

	lis, err := net.Listen("tcp", grpcPort)
	if err != nil {
		log.Fatalf("GRPC allocation error: %v", err)
	}
	grpcServer := grpc.NewServer()
	serviceServer := server.NewRocketServer(rokService)
	rocket_bp.RegisterRocketServiceServer(grpcServer, serviceServer)

	reflection.Register(grpcServer)

	log.Printf("rocket Notifier gRPC server Successfully started on %s\n", grpcPort)

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("GRPC error: %v", err)
	}

}
