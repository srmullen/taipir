package cmd

import (
	"fmt"
	"log"
	"net/http"

	"srmullen/taipir/pkg/bus"
	"srmullen/taipir/pkg/server"

	"github.com/spf13/cobra"
)

func newServerCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "server",
		Short: "Start the HTTP API server",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig(cmd)
			if err != nil {
				return err
			}

			s, err := openStore(cfg)
			if err != nil {
				return fmt.Errorf("opening database: %w", err)
			}
			defer s.Close()

			port, _ := cmd.Flags().GetInt("port")
			addr := fmt.Sprintf(":%d", port)

			// Set up EventBus: try NATS, fall back to in-memory.
			var eventBus bus.EventBus
			if cfg.NATS.URL != "" {
				nb, err := bus.NewNATSBus(cfg.NATS.URL)
				if err != nil {
					log.Printf("NATS unavailable (%v), falling back to in-memory bus", err)
					eventBus = bus.NewMemoryBus()
				} else {
					if err := nb.EnsureStream(cfg.NATS.Stream, cfg.NATS.Subjects); err != nil {
						log.Printf("NATS EnsureStream: %v", err)
					}
					eventBus = nb
				}
			} else {
				eventBus = bus.NewMemoryBus()
			}

			srv := server.New(cfg, s, eventBus)

			// Start declarative agent subscriptions from config.
			cancelAgents := srv.StartAgents()
			defer cancelAgents()

			fmt.Fprintf(cmd.OutOrStdout(), "Listening on http://localhost%s\n", addr)
			return http.ListenAndServe(addr, srv)
		},
	}

	cmd.Flags().IntP("port", "p", 8080, "port to listen on")
	return cmd
}
