package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	xrayclient "github.com/amirzabihpour/xrayclient"
	"github.com/amirzabihpour/xrayclient/internal/config"
	"github.com/amirzabihpour/xrayclient/internal/db"
)

var (
	cfgFile  string
	cfg      *config.Config
	client   *xrayclient.XrayClient
	database *db.DB
)

var rootCmd = &cobra.Command{
	Use:   "xrayclient",
	Short: "Xray user management CLI",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		var err error
		cfg, err = config.Load(cfgFile)
		if err != nil {
			return fmt.Errorf("config: %w", err)
		}
		client, err = xrayclient.NewClient(cfg.Xray.Host, cfg.Xray.Port)
		if err != nil {
			return fmt.Errorf("xray connect: %w", err)
		}
		database, err = db.New(cfg.DB)
		if err != nil {
			return fmt.Errorf("database: %w", err)
		}
		return nil
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "./config.yaml", "path to config file")
	rootCmd.AddCommand(userCmd)
	rootCmd.AddCommand(serviceCmd)
}
