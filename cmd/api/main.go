package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "notes-management-api/docs"
	"notes-management-api/internal/auth"
	"notes-management-api/internal/config"
	"notes-management-api/internal/database"
	"notes-management-api/internal/grpcserver"
	"notes-management-api/internal/handler"
	"notes-management-api/internal/middleware"
	"notes-management-api/internal/repository"
	"notes-management-api/internal/service"
	"notes-management-api/proto/notespb"

	"google.golang.org/grpc"
)

// @title Notes Management API
// @version 1.0
// @description REST API for authenticated personal notes management.
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	mongoClient, err := database.Connect(ctx, cfg.MongoDB.URI)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer func() {
		disconnectCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := mongoClient.Disconnect(disconnectCtx); err != nil {
			log.Printf("disconnect database: %v", err)
		}
	}()

	db := mongoClient.Database(cfg.MongoDB.Database)
	if err := database.EnsureIndexes(ctx, db); err != nil {
		log.Fatalf("ensure indexes: %v", err)
	}

	jwtManager := auth.NewJWTManager(cfg.JWT.Secret, cfg.JWT.ExpiryHours)
	userRepo := repository.NewUserRepository(db)
	noteRepo := repository.NewNoteRepository(db)
	authService := service.NewAuthService(userRepo, jwtManager)
	noteService := service.NewNoteService(noteRepo)

	authHandler := handler.NewAuthHandler(authService)
	noteHandler := handler.NewNoteHandler(noteService)
	router := handler.NewRouter(authHandler, noteHandler, middleware.Auth(jwtManager))

	restServer := &http.Server{
		Addr:              ":" + cfg.Server.RESTPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	grpcServer := grpc.NewServer()
	notespb.RegisterNoteServiceServer(grpcServer, grpcserver.NewNoteServer(noteService))

	errCh := make(chan error, 2)
	go func() {
		log.Printf("REST server listening on :%s", cfg.Server.RESTPort)
		if err := restServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- fmt.Errorf("rest server: %w", err)
		}
	}()

	go func() {
		listener, err := net.Listen("tcp", ":"+cfg.GRPC.Port)
		if err != nil {
			errCh <- fmt.Errorf("grpc listen: %w", err)
			return
		}
		log.Printf("gRPC server listening on :%s", cfg.GRPC.Port)
		if err := grpcServer.Serve(listener); err != nil {
			errCh <- fmt.Errorf("grpc server: %w", err)
		}
	}()

	select {
	case <-ctx.Done():
		log.Println("shutting down servers")
	case err := <-errCh:
		log.Printf("server error: %v", err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := restServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("rest shutdown: %v", err)
	}
	grpcServer.GracefulStop()
}
