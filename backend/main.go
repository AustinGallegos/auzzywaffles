package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/config"
	"github.com/AustinGallegos/Parimutuel/backend/db"
	"github.com/AustinGallegos/Parimutuel/backend/realtime"
	"github.com/AustinGallegos/Parimutuel/backend/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type shutdowner interface {
	Shutdown(context.Context) error
}

func gracefulShutdown(s shutdowner, timeout time.Duration) error {
	shutCtx, shutdownCancel := context.WithTimeout(context.Background(), timeout)
	defer shutdownCancel()

	if err := s.Shutdown(shutCtx); err != nil {
		if errors.Is(err, context.Canceled) {
			return nil
		}
		return err
	}
	return nil
}

func drainSignal(sigCh <-chan os.Signal) {
	select {
	case <-sigCh:
	default:
	}
}

func armForceExitOnSignal(sigCh <-chan os.Signal, exit func(int), logf func(string, ...any)) func() {
	stopCh := make(chan struct{})
	go func() {
		select {
		case <-stopCh:
			return
		case <-sigCh:
			if logf != nil {
				logf("second shutdown signal received; forcing exit")
			}
			exit(1)
		}
	}()
	return func() {
		close(stopCh)
	}
}

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal("invalid configuration:", err)
	}

	dsnURL := &url.URL{Scheme: "postgresql"}
	if cfg.DBPassword != "" {
		dsnURL.User = url.UserPassword(cfg.DBUser, cfg.DBPassword)
	} else {
		dsnURL.User = url.User(cfg.DBUser)
	}
	dsnURL.Host = net.JoinHostPort(cfg.DBHost, cfg.DBPort)
	dsnURL.Path = "/" + cfg.DBName

	query := url.Values{}
	query.Set("sslmode", cfg.DBSSLMode)
	if cfg.DBSSLRootCert != "" {
		query.Set("sslrootcert", cfg.DBSSLRootCert)
	}
	dsnURL.RawQuery = query.Encode()
	dsn := dsnURL.String()

	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("cannot connect to db:", err)
	}
	if err := conn.Ping(); err != nil {
		log.Fatal("cannot ping db:", err)
	}
	defer conn.Close()

	store := db.NewStore(conn)

	notifier, err := realtime.NewNotifier(dsn)
	if err != nil {
		log.Fatal("cannot start realtime notifier:", err)
	}
	defer notifier.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	forceExitSigCh := make(chan os.Signal, 2)
	signal.Notify(forceExitSigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(forceExitSigCh)

	if cfg.GinMode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}
	drainController := routes.NewDrainController()
	r := gin.Default()

	allowedOrigins := cfg.CORSAllowedOrigins

	corsCfg := cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowHeaders:     cfg.CORSAllowedHeaders,
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowCredentials: true,
	}
	r.Use(cors.New(corsCfg))

	frontendURL := "/"
	if len(allowedOrigins) > 0 {
		frontendURL = allowedOrigins[0]
	}
	cookieCfg := routes.CookieConfig{Secure: cfg.SecureCookies, Domain: cfg.Domain}
	twitchCfg := routes.TwitchConfig{
		ClientID:           cfg.TwitchClientID,
		ClientSecret:       cfg.TwitchClientSecret,
		RedirectURI:        cfg.TwitchRedirectURI,
		RewardChannelLogin: cfg.TwitchRewardChannelLogin,
		PostAuthURL:        cfg.AuthRedirectURL,
	}
	spotifySearcher := routes.NewSpotifyCatalogSearcher(routes.SpotifyConfig{
		ClientID:     cfg.SpotifyClientID,
		ClientSecret: cfg.SpotifyClientSecret,
	})
	routes.SetupRoutes(r, store, frontendURL, notifier, cookieCfg, twitchCfg, spotifySearcher, drainController)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	// Wait for the first shutdown signal.
	<-ctx.Done()
	drainController.Start()
	log.Println("shutdown signal received; starting graceful shutdown")

	// The first signal can be queued in this channel. Drop it so only a second signal forces exit.
	drainSignal(forceExitSigCh)
	stopForceExit := armForceExitOnSignal(forceExitSigCh, os.Exit, log.Printf)
	defer stopForceExit()

	if err := gracefulShutdown(srv, cfg.ShutdownTimeout); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
		return
	}
	log.Println("server shutdown complete")
}
