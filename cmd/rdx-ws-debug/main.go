package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/websocket"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

type serverConfig struct {
	Addr       string
	WSPath     string
	HealthPath string
	LogLevel   string
}

type healthPayload struct {
	OK bool   `json:"ok"`
	TS string `json:"ts"`
}

func main() {
	cfg := serverConfig{}

	rootCmd := &cobra.Command{
		Use:   "rdx-ws-debug",
		Short: "Minimal WS debug server",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runServer(cmd.Context(), cfg)
		},
	}

	rootCmd.Flags().StringVar(&cfg.Addr, "addr", ":8787", "HTTP listen address")
	rootCmd.Flags().StringVar(&cfg.WSPath, "ws-path", "/ws", "WebSocket endpoint path")
	rootCmd.Flags().StringVar(&cfg.HealthPath, "health-path", "/healthz", "Health check path")
	rootCmd.Flags().StringVar(&cfg.LogLevel, "log-level", "info", "Log level (debug, info, warn, error)")

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func runServer(ctx context.Context, cfg serverConfig) error {
	level, err := zerolog.ParseLevel(cfg.LogLevel)
	if err != nil {
		level = zerolog.InfoLevel
	}
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339}).Level(level)

	mux := http.NewServeMux()
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}

	mux.HandleFunc(cfg.WSPath, func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Error().Err(err).Str("remote", r.RemoteAddr).Msg("ws upgrade failed")
			return
		}
		defer conn.Close()

		log.Info().Str("remote", r.RemoteAddr).Msg("ws connected")
		defer log.Info().Str("remote", r.RemoteAddr).Msg("ws disconnected")

		for {
			msgType, payload, err := conn.ReadMessage()
			if err != nil {
				log.Warn().Err(err).Str("remote", r.RemoteAddr).Msg("ws read error")
				return
			}
			log.Info().
				Str("remote", r.RemoteAddr).
				Int("message_type", msgType).
				Int("size", len(payload)).
				Str("message", string(payload)).
				Msg("ws message")
		}
	})

	mux.HandleFunc(cfg.HealthPath, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		payload := healthPayload{OK: true, TS: time.Now().Format(time.RFC3339Nano)}
		body, err := json.Marshal(payload)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	})

	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Info().Str("addr", cfg.Addr).Str("ws_path", cfg.WSPath).Str("health_path", cfg.HealthPath).Msg("starting ws debug server")

	errCh := make(chan error, 1)
	go func() {
		errCh <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
		return ctx.Err()
	case err := <-errCh:
		if err == http.ErrServerClosed {
			return nil
		}
		return err
	}
}
