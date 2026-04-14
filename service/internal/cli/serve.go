package cli

import (
	"context"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/bobbysciacchitano/thepartyline/internal/handler"
	"github.com/spf13/cobra"
)

func NewServeCmd(app *App) *cobra.Command {
	var port int

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the HTTP server",
		RunE: func(cmd *cobra.Command, args []string) error {
			router := handler.NewRouter(
				app.Config,
				app.Repository,
				app.AccessKeys,
				app.Customers,
				app.Products,
				app.Reservations,
			)

			srv := &http.Server{
				Addr:    fmt.Sprintf(":%d", port),
				Handler: router,
			}

			ctx, stop := signal.NotifyContext(cmd.Context(), syscall.SIGINT, syscall.SIGTERM)
			defer stop()

			errCh := make(chan error, 1)

			go func() {
				fmt.Fprintf(cmd.OutOrStdout(), "Listening on :%d\n", port)

				if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					errCh <- err
				}
			}()

			select {
			case err := <-errCh:
				return err
			case <-ctx.Done():
				fmt.Fprintln(cmd.OutOrStdout(), "Shutting down...")
				shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

				defer cancel()
				return srv.Shutdown(shutdownCtx)
			}
		},
	}

	cmd.Flags().IntVar(&port, "port", 8080, "Port to listen on")

	return cmd
}
