package cmd

import (
	"deploy/constants"
	"deploy/datastore"
	"deploy/server"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	rootCommand = &cobra.Command{
		Use:   ``,
		Short: "deploy",
		PreRun: func(cmd *cobra.Command, args []string) {
			loadConfigFiles()
		},
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("deploy")
		},
	}
	serveHTTP = &cobra.Command{
		Use:   `serve-http`,
		Short: "Start HTTP server",
		PreRun: func(cmd *cobra.Command, args []string) {
			loadConfigFiles()
			datastore.Get()
		},
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("Initiating HTTP server")
			server.Initialize()
		},
	}
)

func RegisterCommands() {
	rootCommand.AddCommand(serveHTTP)
}

func loadConfigFiles() {

	viper.AutomaticEnv()
	currentEnv := viper.GetString(constants.ENVIRONMENT)
	fmt.Printf("Current env: %s\n", currentEnv)

	viper.SetConfigType("yaml")
	switch currentEnv {
	case constants.ENVIRONMENT_PRODUCTION:
		viper.AddConfigPath("./config")
		viper.SetConfigName("prod")
		err := viper.ReadInConfig()
		if err != nil {
			panic(err)
		}
	case constants.ENVIRONMENT_STAGING:
		viper.AddConfigPath("./config")
		viper.SetConfigName("stage")
		err := viper.ReadInConfig()
		if err != nil {
			panic(err)
		}
	case constants.ENVIRONMENT_DOCKER:
		viper.AddConfigPath("./config")
		viper.SetConfigName("docker")
		err := viper.ReadInConfig()
		if err != nil {
			panic(err)
		}
	default:
		viper.AddConfigPath("./config")
		viper.SetConfigName("dev")
		err := viper.ReadInConfig()
		if err != nil {
			panic(err)
		}
	}
	viper.AutomaticEnv()
}
