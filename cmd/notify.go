package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"srmullen/taipir/pkg/bus"

	"github.com/spf13/cobra"
)

func newNotifyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "notify <task-name> <event>",
		Short: "Publish a transition event for a task",
		Long: `Publish a transition event for a task via NATS (or the HTTP API if NATS is not configured).

Example:
  taipir notify implement-auth SUBMIT
`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			taskName := args[0]
			eventName := args[1]

			cfg, err := loadConfig(cmd)
			if err != nil {
				return err
			}

			serverURL, _ := cmd.Flags().GetString("server")

			// Try NATS first if configured.
			if cfg.NATS.URL != "" {
				nb, err := bus.NewNATSBus(cfg.NATS.URL)
				if err == nil {
					subject := "taipir.tasks." + taskName + ".events"
					payload, _ := json.Marshal(map[string]string{"event": eventName})
					if pubErr := nb.Publish(cmd.Context(), subject, payload); pubErr == nil {
						fmt.Fprintf(cmd.OutOrStdout(), "published event %q for task %q via NATS\n", eventName, taskName)
						nb.Close()
						return nil
					}
					nb.Close()
				}
			}

			// Fall back to HTTP API.
			payload, _ := json.Marshal(map[string]string{"event": eventName})
			resp, err := http.Post(
				serverURL+"/api/tasks/"+taskName+"/events",
				"application/json",
				bytes.NewReader(payload),
			)
			if err != nil {
				return fmt.Errorf("HTTP fallback: %w", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				var body map[string]any
				_ = json.NewDecoder(resp.Body).Decode(&body)
				return fmt.Errorf("server returned %d: %v", resp.StatusCode, body)
			}

			var result map[string]any
			_ = json.NewDecoder(resp.Body).Decode(&result)
			fmt.Fprintf(cmd.OutOrStdout(), "published event %q for task %q via HTTP: %v\n", eventName, taskName, result)
			return nil
		},
	}

	cmd.Flags().String("server", "http://localhost:8080", "Taipir server URL (used as HTTP fallback)")
	return cmd
}
