package main

/*
Copyright © 2022 NAME HERE <EMAIL ADDRESS>
*/

import (
	"github.com/spf13/cobra"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"kubero/bkp/kuberoCli"
	"kubero/pkg/api"
	"log"
)

var rootCmd = &cobra.Command{
	Use:   "kubero",
	Short: "Kubero is a platform as a service (PaaS) that enables developers to build, run, and operate applications on Kubernetes.",
	Long: `
	,--. ,--.        ,--.
	|  .'   /,--.,--.|  |-.  ,---. ,--.--. ,---.
	|  .   ' |  ||  || .-. '| .-. :|  .--'| .-. |
	|  |\   \'  ''  '| '-' |\   --.|  |   ' '-' '
	'--' '--' '----'  '---'  '----''--'    '---'
Documentation:
  https://docs.kubero.dev
`,
	Version: kuberoCli.CliVersion,
}

func init() {
	// Connect to the database
	db, err := gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Create the database tables
	autoMigrateErr := db.AutoMigrate(&api.Metadata{}, &api.GitKeys{}, &api.GitRepository{}, &api.GitWebhook{}, &api.Git{}, &api.Build{}, &api.Fetch{}, &api.Run{}, &api.Buildpack{}, &api.Phase{}, &api.PipelineSpec{}, &api.PipelineCRD{}, &api.AppSpec{}, &api.AppCRD{})
	if autoMigrateErr != nil {
		log.Fatal("Failed to create database tables:", autoMigrateErr)
		return
	}
}

func main() {
	SetUsageDefinition(rootCmd)
	kuberoCli.Execute(rootCmd)
}

// var configPath = os.Getenv("HOME") + "/.config/kubero-cli"
