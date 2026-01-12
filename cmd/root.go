package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Version: "1.0.0",
	Use:     "pcheck",
	Short:   "Fast TCP port scanner and connectivity checker",
	Long: `pcheck - short for Port Check tool - performs TCP port checks on a list of hosts.

pcheck allows you to add, list, and delete hosts from the list.
pcheck executes a port scan on specified TCP ports. You can customize the
target ports using a command line flag.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	// List core commands separately on help pages
	rootCmd.AddGroup(&cobra.Group{ID: "core", Title: "Core Commands:"})
	scanCmd.GroupID = "core"
	hostsCmd.GroupID = "core"

	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.CompletionOptions.DisableDefaultCmd = true

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.pcheck.yaml)")
	rootCmd.PersistentFlags().StringP("hosts-file", "f", "pcheck.hosts", "pcheck hosts file")

	replacer := strings.NewReplacer("-", "_")
	viper.SetEnvKeyReplacer(replacer)
	viper.SetEnvPrefix("PCHECK")

	viper.BindPFlag("hosts-file", rootCmd.PersistentFlags().Lookup("hosts-file"))

	versionTemplate := `{{printf "%s: %s - version %s\n" .Name .Short .Version}}`
	rootCmd.SetVersionTemplate(versionTemplate)
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
	} else {
		// Find home directory.
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)

		// Search config in the current directory first (Project Root)
		viper.AddConfigPath(".")
		// Search config in the home directory
		viper.AddConfigPath(home)

		viper.SetConfigType("yaml")
		viper.SetConfigName(".pcheck")
	}

	viper.AutomaticEnv() // read in environment variables that match

	// If a config file is found, read it in.
	if err := viper.ReadInConfig(); err == nil {
		fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	}
}
