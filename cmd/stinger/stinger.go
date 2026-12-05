package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/lmittmann/tint"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

type Options struct {
	Addr    string `mapstructure:"addr"`
	Json    bool   `mapstructure:"json"`
	Verbose bool   `mapstructure:"verbose"`

	HornetAddr string `mapstructure:"hornet_addr"`

	ShutdownTimeout time.Duration `mapstructure:"shutdown-timeout"`
}

func main() {
	opts := &Options{}
	cmd := cobra.Command{
		Short:         "stinger 🦂",
		Long:          "Stinger is a single binary launcher for a CloudJam Dataplane 🦂",
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if err := viper.Unmarshal(opts); err != nil {
				return err
			}
			level := slog.LevelInfo
			if opts.Verbose {
				level = slog.LevelDebug
			}
			if opts.Json {
				slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
					AddSource: true,
					Level:     level,
				})))
			} else {
				slog.SetDefault(slog.New(tint.NewTextHandler(os.Stdout, &tint.Options{
					AddSource:  true,
					Level:      level,
					TimeFormat: time.Kitchen,
				})))
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return Start(cmd.Context(), opts)
		},
	}
	cmd.Flags().BoolP("json", "", false, "enable json logs")
	cmd.Flags().BoolP("verbose", "", false, "enable verbose logs")
	cmd.Flags().StringP("addr", "", "0.0.0.0:8000", "location of the stringer server entrypoint")
	cmd.Flags().StringP("hornet-addr", "", "dash.cloudjam.org", "location of the hornet control plane server")

	cmd.Flags().DurationP("shutdown-timeout", "", time.Second*5, "maximum time to wait for one shutdown step")

	viper.BindPFlags(cmd.Flags())
	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
	viper.AutomaticEnv()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	if err := cmd.ExecuteContext(ctx); err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
}
