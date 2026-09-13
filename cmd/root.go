package cmd

import (
	"errors"
	"os"

	"github.com/wkqco33/wcli"

	"ai-monitoring/config"
	"ai-monitoring/logger"
)

var (
	debug      bool
	configPath string
)

var rootCmd = &wcli.Command{
	Use:   "pcam",
	Short: "AI PC Monitoring System",
	Long:  "Automatically monitors PC state and uses LLM to analyze anomalies.",
	PersistentPreRun: func(ctx *wcli.Context) error {
		logger.Init(debug)
		if err := config.Load(configPath); err != nil {
			if configPath == config.GetDefaultConfigPath() && errors.Is(err, os.ErrNotExist) {
				return nil
			}
			return err
		}
		return nil
	},
}

func Execute() {
	if err := rootCmd.Execute(os.Args[1:]); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&debug, "debug", "d", false, "Enable debug mode")
	rootCmd.PersistentFlags().StringVar(&configPath, "config", "c", config.GetDefaultConfigPath(), "Path to configuration file")
}
