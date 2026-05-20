package config

import (
	"database/sql"
	"fmt"
	"jonathangunawan30/threadly/internal/delivery/http"
	"jonathangunawan30/threadly/internal/delivery/http/handler"
	repository_impl "jonathangunawan30/threadly/internal/repository/impl"
	service_impl "jonathangunawan30/threadly/internal/service/impl"
	netHttp "net/http"

	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func Bootstrap(config *viper.Viper, log *logrus.Logger, db *sql.DB, validate *validator.Validate) {
	userRepository := repository_impl.NewUserRepository(log)
	postRepository := repository_impl.NewPostRepository(log)
	commentRepository := repository_impl.NewCommentRepository(log)

	userService := service_impl.NewUserService(log, db, validate, userRepository)
	postService := service_impl.NewPostService(log, db, postRepository)
	commentService := service_impl.NewCommentService(log, db, commentRepository)

	userHandler := handler.NewUserHandler(log, userService)
	postHandler := handler.NewPostHandler(log, postService)
	commentHandler := handler.NewCommentHandler(log, commentService)

	router := http.NewRouter(userHandler, postHandler, commentHandler, log, config)

	port := config.GetInt("APP_PORT")
	if port == 0 {
		port = 3000
	}

	address := fmt.Sprintf(":%d", port)
	log.Infof("Server started at %s", address)
	err := netHttp.ListenAndServe(address, router)
	if err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
