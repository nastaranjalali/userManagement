package handlers

import (
	"encoding/json"
	"interviewLiveCode/internal/app/services"
	"net/http"
	"strconv"
)

type UserHandler interface {
	GetUser(w http.ResponseWriter, r *http.Request)
}

type UserHandlerImpl struct {
	userManagementService services.UserManagementService
}

func NewUserHandler(s services.UserManagementService) UserHandler {
	return &UserHandlerImpl{
		userManagementService: s,
	}
}

func (uh *UserHandlerImpl) GetUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id := r.URL.Query().Get("id")

	if len(id) == 0 {
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "id is required",
		})
		return
	}

	idInt, err := strconv.Atoi(id)
	if err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "id must be a number",
		})
		return
	}

	user, err := uh.userManagementService.GetUserByID(idInt)
	if err != nil {
		// ideally detect not-found vs internal error
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "something went wrong: " + err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"data": user,
	})
}
