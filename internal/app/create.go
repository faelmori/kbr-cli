package app

import (
	"fmt"
	"github.com/i582/cfmt/cmd/cfmt"
	"github.com/spf13/viper"
	api2 "kubero/pkg/api"
	"log"
	"os/exec"
)

func CreateApp() {

	appCRD := appForm()

	WriteAppYaml(appCRD)

	_, _ = cfmt.Println("\n\n{{Created appCRD.yaml}}::green")
}

func CreatePipeline() api2.PipelineCRD {

	LoadConfigs(pipelineName)

	LoadRepositories()
	LoadContexts()
	LoadBuildpacks()
	pipelineCRD := pipelinesForm()

	WritePipelineYaml(pipelineCRD)

	_, _ = cfmt.Println("\n\n{{Created pipeline.yaml}}::green")
	_, _ = cfmt.Println(pipelineName)

	return pipelineCRD
}

func CreatePipelineAndApp() {
	createPipelineAndApp := PromptLine("Create a new pipeline", "[y,n]", "y")
	if createPipelineAndApp == "y" {
		CreatePipeline()
	}

	pipelinesList := GetAllLocalPipelines()
	EnsurePipelineIsSet(pipelinesList)
	EnsureStageNameIsSet()
	EnsureAppNameIsSet()
	CreateApp()
}

func CreateInstanceForm() {
	fmt.Println("Create a new instance")

	instanceName := PromptLine("Enter the name of the instance", "", "")
	instanceApiurl := PromptLine("Enter the API URL of the instance", "", "http://localhost:80")
	instancePath := viper.ConfigFileUsed()

	personalInstanceList := viper.GetStringMap("instances")

	personalInstanceList[instanceName] = Instance{
		Name:       instanceName,
		ApiUrl:     instanceApiurl,
		ConfigPath: instancePath,
	}

	viper.Set("instances", personalInstanceList)

	instanceNameList = append(instanceNameList, instanceName)

	SetCurrentInstance(instanceName)

}

func CreateNamespace(namespace string) {

	kuberoNSInstalled, _ := exec.Command("kubectl", "get", "ns", namespace).Output()
	if len(kuberoNSInstalled) > 0 {
		_, _ = cfmt.Printf("{{✓ Namespace %s exists}}::lightGreen\n", namespace)
	} else {
		_, kuberoNSErr := exec.Command("kubectl", "create", "namespace", namespace).Output()
		if kuberoNSErr != nil {
			fmt.Println("Failed to run command to create the namespace. Try running this command manually: kubectl create namespace " + namespace)
			log.Fatal(kuberoNSErr)
		} else {
			_, _ = cfmt.Printf("{{✓ Namespace %s created}}::lightGreen\n", namespace)
		}
	}
}
