/*
Copyright © 2024 infladoor - <support@infladoor.com>
*/
package cmd

import (
	"os"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/wiredoor/wiredoor-cli/utils"
	"github.com/wiredoor/wiredoor-cli/version"
	"github.com/wiredoor/wiredoor-cli/wiredoor"
)

var showVersion bool
var insecure bool

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "wiredoor",
	Short: "Wiredoor CLI - ingress as a service",
	Long:  "Wiredoor CLI lets you securely connect, expose, and manage nodes and services with Wiredoor Server.",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		utils.InitConsole(utils.ConsoleOptions{})
		if cmd.Name() == "connect" || cmd.Name() == "login" {
			cmd.SilenceUsage = true
			server, _ := cmd.Flags().GetString("url")
			if insecure {
				return wiredoor.CheckServerTrust(server, wiredoor.TrustOnFirstUse)
			}
			if utils.IsInteractive() {
				return wiredoor.CheckServerTrust(server, confirmCertificate)
			}
			if cmd.Name() == "connect" {
				return wiredoor.CheckServerTrust(server, nil)
			}
		}
		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {
		hasFlags := false
		cmd.Flags().Visit(func(f *pflag.Flag) {
			hasFlags = true
		})

		if len(args) == 0 && !hasFlags {
			_ = cmd.Help()
			return
		}
		if showVersion {
			utils.Terminal().Printf("Wiredoor CLI version: %s\n", version.Version)
			os.Exit(0)
		}
	},
}

func confirmCertificate(host, fingerprint string, changed bool) bool {
	if changed {
		utils.Terminal().Warnf("The certificate for %s has changed. Verify the new fingerprint before continuing.", host)
	} else {
		utils.Terminal().Printf("%s uses a self-signed certificate, which is the default for Wiredoor.", host)
		utils.Terminal().Println("Check the fingerprint with your server administrator before accepting.")
	}
	utils.Terminal().KV("Fingerprint (SHA-256)", fingerprint)
	var accept bool
	prompt := &survey.Confirm{Message: "Trust and remember this certificate?"}
	return survey.AskOne(prompt, &accept) == nil && accept
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	connectCmd.Flags().BoolVar(&insecure, "insecure", false,
		"Automatically accept the first self-signed certificate only")
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.
	rootCmd.Root().CompletionOptions.DisableDefaultCmd = true
	rootCmd.PersistentFlags().BoolVarP(&showVersion, "version", "v", false, "Show Wiredoor CLI version")
}

func RootCmd() *cobra.Command {
	return rootCmd
}
