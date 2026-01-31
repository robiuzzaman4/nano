package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/robiuzzaman4/nano/application/service"
	"github.com/robiuzzaman4/nano/infra/config"
	"github.com/robiuzzaman4/nano/infra/db"
	"github.com/robiuzzaman4/nano/infra/http/handler"
	"github.com/robiuzzaman4/nano/infra/http/middleware"
	"github.com/robiuzzaman4/nano/infra/http/routes"
	"github.com/robiuzzaman4/nano/infra/repo"
)

func main() {

	// config
	cfg := config.GetConfig()

	// db connection
	dbCon, err := db.NewConnection(cfg)
	if err != nil {
		fmt.Println("DB_CONN_ERROR: ", err)
		os.Exit(1)
	}
	// safe close db
	defer dbCon.Close(context.Background())

	// user repo, service, handler
	userRepo := repo.NewUserRepo(dbCon)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	// task repo, service, handler
	taskRepo := repo.NewTaskRepo(dbCon)
	taskService := service.NewTaskService(taskRepo)
	taskHandler := handler.NewTaskHandler(taskService)

	// middleware manager
	manager := middleware.NewManager()
	manager.Use(
		middleware.CORS,
		middleware.Logger,
	)

	// initialize mux and wrapped with manager
	mux := http.NewServeMux()
	wrappedMux := manager.WrapMux(mux)

	// user routes
	routes.UserRoutes(mux, userHandler)
	// task routes
	routes.TaskRoutes(mux, taskHandler)

	// health check
	mux.HandleFunc("/helth", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Service is OK")
	})

	addr := "localhost:" + strconv.Itoa(cfg.Port)

	server := &http.Server{
		Addr:    addr,
		Handler: wrappedMux,
	}

	fmt.Println("Server is running on port:", cfg.Port)

	err = server.ListenAndServe()
	if err != nil {
		fmt.Println("SERVER_LISTEN_ERROR: ", err)
		os.Exit(1)
	}
}
