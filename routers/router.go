package routers

import (
	"fmt"
	"net/http"

	"github.com/yunarsuanto/tulisanku-be/config"
	"github.com/yunarsuanto/tulisanku-be/infra/initiator/handler"
	"github.com/yunarsuanto/tulisanku-be/infra/middleware"
	v1 "github.com/yunarsuanto/tulisanku-be/routers/v1"

	"github.com/gorilla/mux"
)

func InitRouter(handlerCtx *handler.HandlerCtx, mw middleware.MiddlewareInterface, cfg *config.Config) *mux.Router {
	r := mux.NewRouter()

	if cfg.Server.LocalStoragePath != "" {
		staticPath := fmt.Sprintf("/%s", cfg.Server.LocalStoragePath)
		fs := http.FileServer(http.Dir(cfg.Server.LocalStoragePath))
		r.PathPrefix(staticPath).Handler(http.StripPrefix(staticPath, fs))
	}

	s := r.PathPrefix("/api").Subrouter()
	v1.V1Router(handlerCtx, mw, s)

	return r
}
