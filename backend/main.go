package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"path/filepath"
	"time"

	"printer/config"
	"printer/core"
	"printer/middleware"
	"printer/route"
	"printer/service/windows_service"
	"printer/ui"

	"github.com/gin-contrib/gzip"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/memstore"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func main() {
	var serviceMode = flag.Bool(config.ServiceCmdFlag, false, "run as a Windows service")
	flag.Parse()

	err := config.LoadEnvFile()
	if err != nil {
		core.LogAppStartupError(err)
		return
	}

	core.SetupAppLog()

	var runPrintService = func() {
		if err := windows_service.Run(startWebServer); err != nil {
			core.LogAppStartupError(err)
		}
	}

	if *serviceMode == true {
		runPrintService()
	} else {
		// ui.ShowMainWindow()
		ui.ShowTrayIcon(runPrintService)
	}
}

func startWebServer(ctx context.Context) error {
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

	var httpAddr = fmt.Sprintf(":%s", config.GetHttpPort())
	var httpsAddr = fmt.Sprintf(":%s", config.GetHttpsPort())

	var readTimeout = 30 * time.Second
	var writeTimeout = 15 * time.Minute // Printing might take a lot of time.
	var readHeaderTimeout = 5 * time.Second

	var httpServer = &http.Server{
		Addr:              httpAddr,
		Handler:           engine,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	go func() {
		// err = engine.Run(fmt.Sprintf(":%s", webPort))
		// if err != nil {
		// 	core.LogAppStartupError(err)
		// 	return
		// }

		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			core.LogAppStartupError(fmt.Errorf("listen: %w", err))
			return
		}
	}()

	var httpsServer = &http.Server{
		Addr:              httpsAddr,
		Handler:           engine,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	go func() {

		// openssl 1.1.1
		// openssl req -x509 -newkey rsa:4096 -keyout localhost.key -out localhost.crt -sha256 -days 36500 -nodes -subj "/C=cn/ST=zj/O=jx/OU=hy/CN=localhost" -addext "subjectAltName = DNS:localhost"
		// certutil -addstore root localhost.crt

		var certFile = filepath.Join(core.GetAppPath(), "ssl", "localhost.crt")
		var keyFile = filepath.Join(core.GetAppPath(), "ssl", "localhost.key")

		if err := httpsServer.ListenAndServeTLS(certFile, keyFile); err != nil && err != http.ErrServerClosed {
			core.LogAppStartupError(fmt.Errorf("listen: %w", err))
			return
		}
	}()

	if config.AppRelease() == false {
		fmt.Printf("Listening and serving HTTP on %s \n", httpAddr)
		fmt.Printf("Listening and serving HTTPS on %s \n", httpsAddr)
	}

	// Wait for a stop request (Ctrl+C/SIGTERM in console mode, SCM Stop in
	// service mode) and gracefully shut the servers down within 5 seconds.
	<-ctx.Done()

	if config.AppRelease() == false {
		fmt.Println("Shutting down server...")
	}

	// The context is used to inform the server it has 5 seconds to finish the request it is currently handling
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logrus.Warn(fmt.Errorf("Http Server forced to shutdown: %w", err))
	}

	if err := httpsServer.Shutdown(shutdownCtx); err != nil {
		logrus.Warn(fmt.Errorf("Https Server forced to shutdown: %w", err))
	}

	if config.AppRelease() == false {
		fmt.Println("Server exiting")
	}

	return nil
}
