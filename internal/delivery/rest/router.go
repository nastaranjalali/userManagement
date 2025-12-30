package rest

import (
	"interviewLiveCode/internal/delivery/rest/handlers"
	"net/http"
)

type RestServer struct {
	userHandler handlers.UserHandler
}

func NewRestServer(userHandler handlers.UserHandler) *RestServer {
	return &RestServer{userHandler: userHandler}
}

// BuildMux only builds and returns the mux
func (rs *RestServer) BuildMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/user", rs.userHandler.GetUser)
	return mux
}
