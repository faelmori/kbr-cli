package app

import (
	"fmt"
	"github.com/go-resty/resty/v2"
	"github.com/i582/cfmt/cmd/cfmt"
	"github.com/leaanthony/spinner"
	"os"
	"regexp"
	"strconv"
	"time"
)

func UpPipeline() {
	ConfirmationLine("Are you sure you want to deploy the pipeline '"+pipelineName+"'?", "y")

	pipeline := LoadLocalPipeline(pipelineName)
	_, deployPipelineErr := apiObj.DeployPipeline(pipeline)
	if deployPipelineErr != nil {
		_, _ = cfmt.Println("{{Error deploying pipeline}}::red", deployPipelineErr)
		return
	}
}

func UpApp() {
	ConfirmationLine("Are you sure you want to deploy the app "+appName+" to "+pipelineName+"?", "y")
	appObj := LoadLocalApp(pipelineName, stageName, appName)
	appObj.Spec.Pipeline = pipelineName             // ensure pipeline is set
	appObj.Spec.Phase = stageName                   // ensure stage is set
	appObj.Spec.Security.VulnerabilityScans = false // TODO: ask for this
	_, DeployAppErr := apiObj.DeployApp(appObj)
	if DeployAppErr != nil {
		_, _ = cfmt.Println("{{Error deploying app}}::red", DeployAppErr)
		return
	}
}

func UpAllPipelines() {

	ConfirmationLine("Are you sure you want to deploy all pipelines?", "y")
	pipelinesConfigs := LoadAllLocalPipelines()

	_, _ = cfmt.Println("{{Deploying all pipelines}}::yellow")

	for _, pipelineCRD := range pipelinesConfigs {
		_, _ = cfmt.Println("{{Deploying pipeline}}::yellow " + pipelineCRD.Spec.Name + "")
		_, deployPipelineErr := apiObj.DeployPipeline(pipelineCRD)
		if deployPipelineErr != nil {
			_, _ = cfmt.Println("{{Error deploying pipeline}}::red", deployPipelineErr)
			return
		}
	}
}

func StartTunnel() {

	promptWarning("WARNING: your traffic will routed thru localtunnel.me")

	if tunnelSubdomain == "" {
		tunnelSubdomainSugestion := "kubero-" + generateRandomString(10, "abcdefghijklmnopqrstuvwxyz0123456789")

		if currentInstance.Tunnel.Subdomain != "" {
			tunnelSubdomainSugestion = currentInstance.Tunnel.Subdomain
		} else if currentInstance.Name != "" {
			tunnelSubdomainSugestion = "kubero-" + currentInstance.Name
		}

		tunnelSubdomain = promptLine("Subdomain", "", tunnelSubdomainSugestion)
	}

	// Check if subdomain is valid
	// localtunnel.me allows only lowercasae letters, numbers and dashes
	if !regexp.MustCompile(`^[a-z0-9-]+$`).MatchString(tunnelSubdomain) {
		_, _ = cfmt.Println("{{✖}}::red Subdomain {{" + tunnelSubdomain + "}}::yellow can only contain lowercase letters, numbers and dashes")
		os.Exit(1)
	}

	// genereate a subdomain if the user entered "-"
	if tunnelSubdomain == "-" {
		tunnelSubdomain = ""
	}

	ipclient := resty.New().R()
	ipres, err := ipclient.Get("https://api.ipify.org")
	if err != nil {
		_, _ = cfmt.Println("{{✖}}::red Error getting your IP")
		os.Exit(1)
	}
	_, _ = cfmt.Println()
	_, _ = cfmt.Println("  Endpoint IP (Tunnel Password) : {{" + ipres.String() + "}}::cyan")
	_, _ = cfmt.Println("  Destination Host              : {{" + tunnelHost + "}}::cyan")
	_, _ = cfmt.Println("  Destination Port              : {{" + strconv.Itoa(tunnelPort) + "}}::cyan\n\n")

	spinnerObj := spinner.New()
	spinnerObj.Start("Waiting for tunnel to be ready")

	tunnel, err := localtunnel.New(
		tunnelPort,
		tunnelHost,
		localtunnel.Options{
			Subdomain: tunnelSubdomain,
			//BaseURL:        "https://localtunnel.me",
			MaxConnections: 5,
		},
	)
	if err != nil {
		spinnerObj.Error("Error creating tunnel : " + err.Error())
		//cfmt.Println("{{✖}}::red Error creating tunnel : " + err.Error() + "")
		os.Exit(1)
	}
	defer func(tunnel *localtunnel.LocalTunnel) {
		localTunnelErr := tunnel.Close()
		if localTunnelErr != nil {
			fmt.Println("Error closing tunnel : " + localTunnelErr.Error())
		}
	}(tunnel)

	spinnerObj.UpdateMessage(cfmt.Sprint("Tunnel active at {{" + tunnel.URL() + "}}::cyan with an expiration of {{" + tunnelDuration + "}}::cyan"))
	//cfmt.Println("{{✔}}::green Tunnel created at {{" + tunnel.URL() + "}}::cyan with an expiration of {{" + tunnelDuration + "}}::cyan")

	tunnelTimeout, err := time.ParseDuration(tunnelDuration)
	if err != nil {
		_, _ = cfmt.Println("{{✗}}::red Error parsing timeout")
		os.Exit(1)
	}

	time.Sleep(tunnelTimeout * time.Second)

}

func DownPipeline() {
	pipelinesList := GetAllRemotePipelines()
	ensurePipelineIsSet(pipelinesList)
	DownPipelineByName(pipelineName)
}

func DownPipelineByName(pipelineName string) {
	confirmationLine("Are you sure you want to undeploy the pipeline '"+pipelineName+"'?", "y")

	_, err := api.UnDeployPipeline(pipelineName)
	if err != nil {
		panic("Unable to undeploy Pipeline")
	}
}

func DownApp() {

	pipelinesList := GetAllRemotePipelines()
	ensurePipelineIsSet(pipelinesList)

	ensureStageNameIsSet()

	appsList := GetAllRemoteApps()
	ensureAppNameIsSelected(appsList)

	confirmationLine("Are you sure you want to undeploy the app "+appName+" from "+stageName+" in "+pipelineName+"?", "y")

	_, err := api.UnDeployApp(pipelineName, stageName, appName)
	if err != nil {
		panic("Unable to undeploy App")
	}
}

func DownAllPipelines() {
	confirmationLine("Are you sure you want to undeploy all pipelines?", "y")
	pipelinesList := GetAllLocalPipelines()
	for _, pipeline := range pipelinesList {
		DownPipelineByName(pipeline)
	}
}
