package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"printer/config"
	"printer/core"
	"printer/middleware"
	"printer/route"

	"github.com/gin-contrib/gzip"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/memstore"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func main() {

	err := config.LoadEnvFile()
	if err != nil {
		core.LogAppStartupError(err)
		return
	}

	core.SetupAppLog()

	if config.AppDebug() {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	var engine = gin.Default()

	var store sessions.Store

	store = memstore.NewStore([]byte(config.SessionSecret))
	store.Options(sessions.Options{
		Path:   "/", // this must be set, otherwise different session ids may be generated under different paths
		MaxAge: config.SessionTimeoutSeconds,
	})

	engine.Use(sessions.Sessions(config.SessionName, store))

	// place these middlewares after the session configuration above so that session can be used in the middlewares
	// the topmost middleware executes first and exits last

	// this must be placed after engine.Use(middleware.Site()),
	// otherwise, after an exception is caught in Site(), the compression process will be interrupted unexpectedly, and the client will not receive the response data
	// engine.Use(gzip.Gzip(gzip.DefaultCompression))

	engine.Use(middleware.Site())
	engine.Use(middleware.CrossSite())

	// if configured as a backend behind a reverse proxy, this gzip compression is not needed
	engine.Use(gzip.Gzip(gzip.DefaultCompression)) // keep it here, the main errors are handled by action.Handle()

	// route
	route.Route(engine)

	var webPort = config.GetHttpPort()

	// err = engine.Run(fmt.Sprintf(":%s", webPort))
	// if err != nil {
	// 	core.LogAppStartupError(err)
	// 	return
	// }

	var addr = fmt.Sprintf(":%s", webPort)

	var srv = &http.Server{
		Addr:              addr,
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			core.LogAppStartupError(fmt.Errorf("listen: %w", err))
			return
		}
	}()

	if config.AppRelease() == false {
		fmt.Printf("Listening and serving HTTP on %s \n", addr)
	}

	// Wait for interrupt signal to gracefully shutdown the server with a timeout of 5 seconds.
	quit := make(chan os.Signal, 1)
	// kill (no param) default send syscall.SIGTERM
	// kill -2 is syscall.SIGINT
	// kill -9 is syscall.SIGKILL but can't be catch, so don't need add it
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	if config.AppRelease() == false {
		fmt.Println("Shutting down server...")
	}

	// The context is used to inform the server it has 5 seconds to finish the request it is currently handling
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logrus.Warn(fmt.Errorf("Server forced to shutdown: %w", err))
	}

	if config.AppRelease() == false {
		fmt.Println("Server exiting")
	}
}
