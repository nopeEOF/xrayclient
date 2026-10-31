package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/amirzabihpour/xrayclient/internal/service"
)

var serviceCmd = &cobra.Command{
	Use:   "service",
	Short: "Start background sync service",
	RunE: func(cmd *cobra.Command, args []string) error {
		firstRun, _ := cmd.Flags().GetBool("first-run")
		svc := service.New(client, database, cfg)

		if firstRun {
			fmt.Println("Loading users into xray...")
			if err := svc.LoadUsersIntoXray(); err != nil {
				return err
			}
		}

		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer cancel()

		svc.Run(ctx)
		return nil
	},
}

func init() {
	serviceCmd.Flags().BoolP("first-run", "f", false, "load all active DB users into xray on startup")
}
