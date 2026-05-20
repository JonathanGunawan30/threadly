package handler

import (
	"errors"
	"jonathangunawan30/threadly/internal/entity/request"
	ErrInternal "jonathangunawan30/threadly/internal/error"
	"jonathangunawan30/threadly/internal/helper"
	"jonathangunawan30/threadly/internal/service"
	"net/http"

	"github.com/julienschmidt/httprouter"
	"github.com/sirupsen/logrus"
)

type UserHandler struct {
	log         *logrus.Logger
	userService service.UserService
}

func NewUserHandler(log *logrus.Logger, userService service.UserService) *UserHandler {
	return &UserHandler{log: log, userService: userService}
}

func (u *UserHandler) Register(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	registerRequest := &request.UserRegisterRequest{}
	err := helper.ReadFromRequestBody(r, registerRequest)
	if err != nil {
		u.log.Errorf("failed to decode request body: %v", err)
		helper.WriteJSON(u.log, w, http.StatusBadRequest, helper.WrapResponse(http.StatusBadRequest, err.Error(), nil))
		return
	}

	userResponse, err := u.userService.Register(r.Context(), registerRequest)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrInternal.ErrValidation) {
			status = http.StatusBadRequest
		} else if errors.Is(err, ErrInternal.ErrEmailAlreadyExists) {
			status = http.StatusConflict
		}

		helper.WriteJSON(u.log, w, status, helper.WrapResponse(status, err.Error(), nil))
		return
	}

	helper.WriteJSON(u.log, w, http.StatusCreated, helper.WrapResponse(http.StatusCreated, "Created", userResponse))
}

func (u *UserHandler) GetAll(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	userResponses, err := u.userService.GetAll(r.Context())
	if err != nil {
		u.log.Errorf("failed to get all users: %v", err)
		helper.WriteJSON(u.log, w, http.StatusInternalServerError, helper.WrapResponse(http.StatusInternalServerError, err.Error(), nil))
		return
	}

	helper.WriteJSON(u.log, w, http.StatusOK, helper.WrapResponse(http.StatusOK, "OK", userResponses))
}
