package cmd

import (
	"fmt"
	"net/http"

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

			srv := server.New(cfg, s)

			fmt.Fprintf(cmd.OutOrStdout(), "Listening on http://localhost%s\n", addr)
			return http.ListenAndServe(addr, srv)
		},
	}

	cmd.Flags().IntP("port", "p", 8080, "port to listen on")
	return cmd
}
