package http

import (
	"jonathangunawan30/threadly/internal/delivery/http/handler"
	"jonathangunawan30/threadly/internal/delivery/http/middleware"

	"github.com/julienschmidt/httprouter"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func NewRouter(userHandler *handler.UserHandler, postHandler *handler.PostHandler, commentHandler *handler.CommentHandler, log *logrus.Logger, config *viper.Viper) *httprouter.Router {
	router := httprouter.New()

	router.POST("/api/users", middleware.AuthMiddleware(log, config, userHandler.Register))
	router.GET("/api/users", middleware.AuthMiddleware(log, config, userHandler.GetAll))

	router.GET("/api/posts", middleware.AuthMiddleware(log, config, postHandler.GetAll))
	router.POST("/api/posts", middleware.AuthMiddleware(log, config, postHandler.Create))
	router.GET("/api/posts/:postID", middleware.AuthMiddleware(log, config, postHandler.GetDetail))
	router.PUT("/api/posts/:postID", middleware.AuthMiddleware(log, config, postHandler.Update))
	router.DELETE("/api/posts/:postID", middleware.AuthMiddleware(log, config, postHandler.Delete))

	router.GET("/api/comments", middleware.AuthMiddleware(log, config, commentHandler.GetAll))
	router.POST("/api/comments", middleware.AuthMiddleware(log, config, commentHandler.Create))
	router.DELETE("/api/comments/:commentID", middleware.AuthMiddleware(log, config, commentHandler.Delete))

	return router
}
