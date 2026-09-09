package auth

import (
	"database/sql"
	"net/http"

	"github.com/lucas-wyd/simple-web-forum/internal/api"
	"github.com/lucas-wyd/simple-web-forum/internal/handlers"
)

const (
	Login = "auth.HandleLogin"
	Register = "auth.HandleRegister"

	ErrEncodeView              = "Failed to encode data in %s"
)

func HandleLogin(w http.ResponseWriter, r *http.Request, db *sql.DB) (*api.Response, error) {
	return handlers.CreateAPIHandler(api.Login, Login)(w, r, db)	
}

func HandleRegister(w http.ResponseWriter, r *http.Request, db *sql.DB) (*api.Response, error) {
	return handlers.CreateAPIHandler(api.Register, Register)(w, r, db)	
}