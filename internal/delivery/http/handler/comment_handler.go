package handler

import (
	"errors"
	"jonathangunawan30/threadly/internal/entity/request"
	ErrInternal "jonathangunawan30/threadly/internal/error"
	"jonathangunawan30/threadly/internal/helper"
	"jonathangunawan30/threadly/internal/service"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
	"github.com/sirupsen/logrus"
)

type CommentHandler struct {
	log            *logrus.Logger
	commentService service.CommentService
}

func NewCommentHandler(log *logrus.Logger, commentService service.CommentService) *CommentHandler {
	return &CommentHandler{log: log, commentService: commentService}
}

func (c *CommentHandler) Create(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	createRequest := &request.CommentCreateRequest{}
	err := helper.ReadFromRequestBody(r, createRequest)
	if err != nil {
		c.log.Errorf("failed to decode request body: %v", err)
		helper.WriteJSON(c.log, w, http.StatusBadRequest, helper.WrapResponse(http.StatusBadRequest, err.Error(), nil))
		return
	}

	commentResponse, err := c.commentService.Create(r.Context(), createRequest)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrInternal.ErrValidation) {
			status = http.StatusBadRequest
		}

		helper.WriteJSON(c.log, w, status, helper.WrapResponse(status, err.Error(), nil))
		return
	}

	helper.WriteJSON(c.log, w, http.StatusCreated, helper.WrapResponse(http.StatusCreated, "Created", commentResponse))
}

func (c *CommentHandler) GetAll(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	commentResponses, err := c.commentService.GetAll(r.Context())
	if err != nil {
		c.log.Errorf("failed to get all comments: %v", err)
		helper.WriteJSON(c.log, w, http.StatusInternalServerError, helper.WrapResponse(http.StatusInternalServerError, err.Error(), nil))
		return
	}

	helper.WriteJSON(c.log, w, http.StatusOK, helper.WrapResponse(http.StatusOK, "OK", commentResponses))
}

func (c *CommentHandler) Delete(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	commentID, err := strconv.Atoi(params.ByName("commentID"))
	if err != nil {
		c.log.Errorf("invalid comment id: %v", err)
		helper.WriteJSON(c.log, w, http.StatusBadRequest, helper.WrapResponse(http.StatusBadRequest, "Invalid comment id", nil))
		return
	}

	err = c.commentService.Delete(r.Context(), commentID)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrInternal.CommentNotFound) {
			status = http.StatusNotFound
		}

		helper.WriteJSON(c.log, w, status, helper.WrapResponse(status, err.Error(), nil))
		return
	}

	helper.WriteJSON(c.log, w, http.StatusOK, helper.WrapResponse(http.StatusOK, "OK", nil))
}
