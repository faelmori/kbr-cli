package app

import (
	"fmt"
	"github.com/AlecAivazis/survey/v2"
	api2 "kubero/pkg/api"
	"strconv"
)

func appForm() api2.AppCRD {

	var appCRD api2.AppCRD

	appconfig := LoadAppConfig(pipelineName, stageName, appName)
	pipelineConfig := LoadPipelineConfig(pipelineName)

	appCRD.APIVersion = "application.kubero.dev/v1alpha1"
	appCRD.Kind = "KuberoApp"

	appCRD.Spec.Name = appName
	appCRD.Spec.Pipeline = pipelineName
	appCRD.Spec.Phase = stageName

	appCRD.Spec.Domain = PromptLine("Domain", "", appconfig.GetString("spec.domain"))

	unmarshalKeyErr := pipelineConfig.UnmarshalKey("spec.git.repository", &appCRD.Spec.Gitrepo)
	if unmarshalKeyErr != nil {
		fmt.Println(unmarshalKeyErr)
		return api2.AppCRD{}
	}

	gitURL := pipelineConfig.GetString("spec.git.repository.sshurl")
	appCRD.Spec.Branch = PromptLine("Branch", gitURL+":", appconfig.GetString("spec.branch"))

	appCRD.Spec.Buildpack = pipelineConfig.GetString("spec.buildpack.name")

	autodeployDefault := "n"
	if !appconfig.GetBool("spec.autodeploy") {
		autodeployDefault = "y"
	}
	autodeploy := PromptLine("Autodeploy", "[y,n]", autodeployDefault)
	if autodeploy == "Y" {
		appCRD.Spec.Autodeploy = true
	} else {
		appCRD.Spec.Autodeploy = false
	}

	envCount, _ := strconv.Atoi(PromptLine("Number of Env Vars", "", "0"))
	appCRD.Spec.EnvVars = []string{}
	for i := 0; i < envCount; i++ {
		appCRD.Spec.EnvVars = append(appCRD.Spec.EnvVars, PromptLine("Env Var", "", ""))
	}

	appCRD.Spec.Image.ContainerPort, _ = strconv.Atoi(PromptLine("Container Port", "8080", appconfig.GetString("spec.image.containerport")))

	appCRD.Spec.Web = api2.Web{}
	appCRD.Spec.Web.ReplicaCount, _ = strconv.Atoi(PromptLine("Web Pods", "1", appconfig.GetString("spec.web.replicacount")))

	appCRD.Spec.Worker = api2.Worker{}
	appCRD.Spec.Worker.ReplicaCount, _ = strconv.Atoi(PromptLine("Worker Pods", "0", appconfig.GetString("spec.worker.replicacount")))

	return appCRD
}

func pipelinesForm() api2.PipelineCRD {

	var pipelineCRD api2.PipelineCRD

	if pipelineName == "" {
		pipelineName = PromptLine("Define a PipelineName name", "", "")
	}
	pipelineCRD.Spec.Name = pipelineName

	pipelineCRD.APIVersion = "application.kubero.dev/v1alpha1"
	pipelineCRD.Kind = "KuberoPipeline"

	fmt.Println("")
	prompt := &survey.Select{
		Message: "Select a buildpack",
		Options: buildPacksSimpleList,
	}
	askOneErr := survey.AskOne(prompt, &pipelineCRD.Spec.Buildpack.Name)
	if askOneErr != nil {
		fmt.Println(askOneErr.Error())
		return api2.PipelineCRD{}
	}

	pipelineConfig := LoadPipelineConfig(pipelineName)

	domain := pipelineConfig.GetString("spec.domain")
	pipelineCRD.Spec.Domain = PromptLine("FQDN Domain ", "", domain)

	// those fields are deprecated and may be removed in the future
	pipelineCRD.Spec.DockerImage = ""
	pipelineCRD.Spec.DeploymentStrategy = "git"

	gitconnection := PromptLine("Connect pipeline to a Git repository (GitOps)", "[y,n]", "n")

	contextDefault := contextSimpleList[0]
	if gitconnection == "y" {
		gitProvider := pipelineConfig.GetString("spec.git.repository.provider")
		pipelineCRD.Spec.Git.Repository.Provider = PromptLine("Repository Provider", fmt.Sprint(repoSimpleList), gitProvider)

		gitURL := pipelineConfig.GetString("spec.git.repository.sshurl")
		pipelineCRD.Spec.Git.Repository.SshUrl = PromptLine("Repository URL", "["+GetGitRemote()+"]", gitURL)

		phaseReview := PromptLine("enable reviewapps", "[y,n]", "n")
		if phaseReview == "y" {
			pipelineCRD.Spec.ReviewApps = true
			pipelineCRD.Spec.Phases = append(pipelineCRD.Spec.Phases, api2.Phase{
				Name:    "review",
				Enabled: true,
				Context: PromptLine("Context for reviewapps", fmt.Sprint(contextSimpleList), contextDefault),
			})
		} else {
			pipelineCRD.Spec.ReviewApps = false
			pipelineCRD.Spec.Phases = append(pipelineCRD.Spec.Phases, api2.Phase{
				Name:    "review",
				Enabled: false,
				Context: "",
			})
		}
	}

	phaseTest := PromptLine("enable test", "[y,n]", "n")
	if phaseTest == "y" {
		pipelineCRD.Spec.Phases = append(pipelineCRD.Spec.Phases, api2.Phase{
			Name:    "test",
			Enabled: true,
			Context: PromptLine("Context for test", fmt.Sprint(contextSimpleList), contextDefault),
		})
	} else {
		pipelineCRD.Spec.Phases = append(pipelineCRD.Spec.Phases, api2.Phase{
			Name:    "test",
			Enabled: false,
			Context: "",
		})
	}

	phaseStage := PromptLine("enable stage", "[y,n]", "n")
	if phaseStage == "y" {
		pipelineCRD.Spec.Phases = append(pipelineCRD.Spec.Phases, api2.Phase{
			Name:    "stage",
			Enabled: true,
			Context: PromptLine("Context for stage", fmt.Sprint(contextSimpleList), contextDefault),
		})
	} else {
		pipelineCRD.Spec.Phases = append(pipelineCRD.Spec.Phases, api2.Phase{
			Name:    "stage",
			Enabled: false,
			Context: "",
		})
	}

	phaseProduction := PromptLine("enable production", "[y,n]", "y")
	if phaseProduction != "n" {
		pipelineCRD.Spec.Phases = append(pipelineCRD.Spec.Phases, api2.Phase{
			Name:    "production",
			Enabled: true,
			Context: PromptLine("Context for production ", fmt.Sprint(contextSimpleList), contextDefault),
		})
	} else {
		pipelineCRD.Spec.Phases = append(pipelineCRD.Spec.Phases, api2.Phase{
			Name:    "production",
			Enabled: false,
			Context: "",
		})
	}

	return pipelineCRD
}
