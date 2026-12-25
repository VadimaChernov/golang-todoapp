package core_http_server

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	core_logger "github.com/VadimaChernov/golang-todoapp/internal/core/logger"
	core_http_middlewear "github.com/VadimaChernov/golang-todoapp/internal/core/transport/http/middleware"
	"go.uber.org/zap"
)

type HTTPServer struct{
	mux *http.ServeMux
	config Config
	log *core_logger.Logger

	middlewear []core_http_middlewear.MiddleWear
}

func NewHTTPServer(config Config, log *core_logger.Logger, middlewear ...core_http_middlewear.MiddleWear)*HTTPServer{
	return &HTTPServer{
		mux: http.NewServeMux(),
		config: config,
		log: log,
		middlewear: middlewear,
	}
}

func(s *HTTPServer)RegisterAPIRouter(routers ...*APIVersionRouter){
	for _, router := range routers{
		prefix := "/api/" + string(router.apiVersion)
		
		s.mux.Handle(
			prefix+"/",
			http.StripPrefix(prefix, router.WithMiddleweare()),
		)
	}
}



func (s *HTTPServer) Run(ctx context.Context) error {
	mux := core_http_middlewear.ChainMiddleWear(s.mux, s.middlewear...)

    server := &http.Server{
        Addr:    s.config.Addr,
        Handler: mux,
    }

    ch := make(chan error, 1)

	go func(){
		defer close(ch)
		s.log.Warn("start HTTP server", zap.String("addr", s.config.Addr))
		err := server.ListenAndServe()
		if !errors.Is(err, http.ErrServerClosed){
			ch <- err
		}
	}()

	select{
	case err := <-ch:
		if err !=nil{
			return fmt.Errorf("Listen and server HTTP %w", err)
		}
	case <-ctx.Done():
		s.log.Warn("Shutdown HTTP server...")
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			s.config.ShutdownTimeout,
		)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err !=nil{
			_ = server.Close()
			return  fmt.Errorf("shutdown HTTP server: %w", err)
		}
		s.log.Warn("HTTP server stopped")
	}
	return nil
}