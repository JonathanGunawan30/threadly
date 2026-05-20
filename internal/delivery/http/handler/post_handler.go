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

type PostHandler struct {
	log         *logrus.Logger
	postService service.PostService
}

func NewPostHandler(log *logrus.Logger, postService service.PostService) *PostHandler {
	return &PostHandler{log: log, postService: postService}
}

func (p *PostHandler) Create(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	createRequest := &request.PostCreateRequest{}
	err := helper.ReadFromRequestBody(r, createRequest)
	if err != nil {
		p.log.Errorf("failed to decode request body: %v", err)
		helper.WriteJSON(p.log, w, http.StatusBadRequest, helper.WrapResponse(http.StatusBadRequest, err.Error(), nil))
		return
	}

	postResponse, err := p.postService.Create(r.Context(), createRequest)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrInternal.ErrValidation) {
			status = http.StatusBadRequest
		}

		helper.WriteJSON(p.log, w, status, helper.WrapResponse(status, err.Error(), nil))
		return
	}

	helper.WriteJSON(p.log, w, http.StatusCreated, helper.WrapResponse(http.StatusCreated, "Created", postResponse))
}

func (p *PostHandler) GetAll(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	postResponses, err := p.postService.GetAll(r.Context())
	if err != nil {
		p.log.Errorf("failed to get all posts: %v", err)
		helper.WriteJSON(p.log, w, http.StatusInternalServerError, helper.WrapResponse(http.StatusInternalServerError, err.Error(), nil))
		return
	}

	helper.WriteJSON(p.log, w, http.StatusOK, helper.WrapResponse(http.StatusOK, "OK", postResponses))
}

func (p *PostHandler) GetDetail(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	postID, err := strconv.Atoi(params.ByName("postID"))
	if err != nil {
		p.log.Errorf("invalid post id: %v", err)
		helper.WriteJSON(p.log, w, http.StatusBadRequest, helper.WrapResponse(http.StatusBadRequest, "Invalid post id", nil))
		return
	}

	postResponse, err := p.postService.GetDetail(r.Context(), postID)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrInternal.PostNotFound) {
			status = http.StatusNotFound
		}

		helper.WriteJSON(p.log, w, status, helper.WrapResponse(status, err.Error(), nil))
		return
	}

	helper.WriteJSON(p.log, w, http.StatusOK, helper.WrapResponse(http.StatusOK, "OK", postResponse))
}

func (p *PostHandler) Update(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	postID, err := strconv.Atoi(params.ByName("postID"))
	if err != nil {
		p.log.Errorf("invalid post id: %v", err)
		helper.WriteJSON(p.log, w, http.StatusBadRequest, helper.WrapResponse(http.StatusBadRequest, "Invalid post id", nil))
		return
	}

	updateRequest := &request.PostUpdateRequest{}
	err = helper.ReadFromRequestBody(r, updateRequest)
	if err != nil {
		p.log.Errorf("failed to decode request body: %v", err)
		helper.WriteJSON(p.log, w, http.StatusBadRequest, helper.WrapResponse(http.StatusBadRequest, err.Error(), nil))
		return
	}

	updateRequest.ID = postID
	postResponse, err := p.postService.Update(r.Context(), updateRequest)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrInternal.PostNotFound) {
			status = http.StatusNotFound
		} else if errors.Is(err, ErrInternal.ErrValidation) {
			status = http.StatusBadRequest
		}

		helper.WriteJSON(p.log, w, status, helper.WrapResponse(status, err.Error(), nil))
		return
	}

	helper.WriteJSON(p.log, w, http.StatusOK, helper.WrapResponse(http.StatusOK, "OK", postResponse))
}

func (p *PostHandler) Delete(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	postID, err := strconv.Atoi(params.ByName("postID"))
	if err != nil {
		p.log.Errorf("invalid post id: %v", err)
		helper.WriteJSON(p.log, w, http.StatusBadRequest, helper.WrapResponse(http.StatusBadRequest, "Invalid post id", nil))
		return
	}

	err = p.postService.Delete(r.Context(), postID)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrInternal.PostNotFound) {
			status = http.StatusNotFound
		}

		helper.WriteJSON(p.log, w, status, helper.WrapResponse(status, err.Error(), nil))
		return
	}

	helper.WriteJSON(p.log, w, http.StatusOK, helper.WrapResponse(http.StatusOK, "OK", nil))
}
