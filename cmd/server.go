package cmd

import (
	"fmt"
	"net/http"
	"path/filepath"

	"srmullen/taipir/pkg/server"

	"github.com/spf13/cobra"
)

func newServerCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "server",
		Short: "Start the HTTP API server",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, reloader, err := loadConfigResolved(cmd)
			if err != nil {
				return err
			}

			s, err := openStore(cfg)
			if err != nil {
				return err
			}
			defer s.Close()

			port, _ := cmd.Flags().GetInt("port")
			addr := fmt.Sprintf(":%d", port)

			cs := server.ConfigSource{
				Path:   filepath.Join(reloader.resolved.Dir, "taipir.toml"),
				Reload: reloader.Load,
			}
			srv := server.New(cfg, s, s.UserStore(), cs)

			fmt.Fprintf(cmd.OutOrStdout(), "Listening on http://localhost%s\n", addr)
			return http.ListenAndServe(addr, srv)
		},
	}

	cmd.Flags().IntP("port", "p", 8080, "port to listen on")
	return cmd
}
