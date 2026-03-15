package api

import (
	"encoding/json"
	"net/http"
)

var _ ServerInterface = (*Server)(nil)

type Server struct{}

func NewServer() Server {
	return Server{}
}

func (Server) GetApiHello(w http.ResponseWriter, r *http.Request) {
	resp := HelloResponse{
		Message: "Hello, World!",
	}

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
