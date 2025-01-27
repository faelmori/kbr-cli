package app

import (
	"fmt"
	"github.com/AlecAivazis/survey/v2"
)

func EnsureIntanceOrCreate() {

	instanceNameList = append(instanceNameList, "<create new>")

	instanceName := SelectFromList("Select an instance", instanceNameList, currentInstanceName)
	if instanceName == "<create new>" {
		CreateInstanceForm()
	} else {
		SetCurrentInstance(instanceName)
	}

}

func EnsurePipelineIsSet(pipelinesList []string) {
	if pipelineName == "" {
		fmt.Println("")
		prompt := &survey.Select{
			Message: "Select a pipeline",
			Options: pipelinesList,
		}
		askOneErr := survey.AskOne(prompt, &pipelineName)
		if askOneErr != nil {
			fmt.Println("Error while selecting pipeline:", askOneErr)
			return
		}
	}
}

func EnsureAppNameIsSet() {
	if appName == "" {
		appName = PromptLine("Define a app name", "", appName)
	}
}

func EnsureStageNameIsSet() {
	if stageName == "" {
		fmt.Println("")
		pipelineConfig := LoadPipelineConfig(pipelineName)
		availablePhases := GetPipelinePhases(pipelineConfig)
		prompt := &survey.Select{
			Message: "Select a stage",
			Options: availablePhases,
		}
		askOneErr := survey.AskOne(prompt, &stageName)
		if askOneErr != nil {
			fmt.Println("Error while selecting stage:", askOneErr)
			return
		}
	}
}

func EnsureAppNameIsSelected(availableApps []string) {
	if appName == "" {
		fmt.Println("")
		prompt := &survey.Select{
			Message: "Select an app",
			Options: availableApps,
		}
		askOneErr := survey.AskOne(prompt, &appName)
		if askOneErr != nil {
			fmt.Println("Error while selecting app:", askOneErr)
			return
		}
	}
}
