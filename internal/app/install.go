package app

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/i582/cfmt/cmd/cfmt"
	"github.com/leaanthony/spinner"
	"gopkg.in/yaml.v3"
	"log"
	"os"
	"os/exec"
	"strings"
	"time"
)

func InstallOLM() {
	openshiftInstalled, _ := exec.Command("kubectl", "get", "deployment", "olm-operator", "-n", "openshift-operator-lifecycle-manager").Output()
	if len(openshiftInstalled) > 0 {
		_, _ = cfmt.Println("{{✓ OLM is already installed}}::lightGreen")
		return
	}

	namespace := "olm"
	olmInstalled, _ := exec.Command("kubectl", "get", "deployment", "olm-operator", "-n", namespace).Output()
	if len(olmInstalled) > 0 {
		_, _ = cfmt.Println("{{✓ OLM is already installed}}::lightGreen")
		return
	}

	olmInstall := PromptLine("2) Install OLM", "[y,n]", "n")
	if olmInstall != "y" {
		installOlm = false
		return
	} else {
		installOlm = true
	}

	olmVersionList := GetGithubVersionList("operator-framework/operator-lifecycle-manager", 10)
	olmRelease := SelectFromList("Select OLM version", olmVersionList, "")
	olmURL := "https://github.com/operator-framework/operator-lifecycle-manager/releases/download/" + olmRelease

	olmSpinner := spinner.New("Install OLM")

	olmCRDInstalled, _ := exec.Command("kubectl", "get", "crd", "subscriptions.operators.coreos.com").Output()
	if len(olmCRDInstalled) > 0 {
		_, _ = cfmt.Println("{{✓ OLM CRD's already installed}}::lightGreen")
	} else {
		_, _ = cfmt.Println("  run command : kubectl create -f " + olmURL + "/olm.yaml")
		olmSpinner.Start("Installing OLM CRDs")
		_, olmCRDErr := exec.Command("kubectl", "create", "-f", olmURL+"/crds.yaml").Output()
		if olmCRDErr != nil {
			fmt.Println("")
			olmSpinner.Error("OLM CRD installation failed. Try running this command manually: kubectl create -f " + olmURL + "/crds.yaml")
			log.Fatal(olmCRDErr)
		} else {
			olmSpinner.Success("OLM CRDs installed successfully")
		}
	}

	_, _ = cfmt.Println("  run command : kubectl create -f " + olmURL + "/olm.yaml")
	olmSpinner.Start("Install OLM")

	_, olmOLMErr := exec.Command("kubectl", "create", "-f", olmURL+"/olm.yaml").Output()
	if olmOLMErr != nil {
		fmt.Println("")
		olmSpinner.Error("Failed to run command. Try running this command manually: kubectl create -f " + olmURL + "/olm.yaml")
		log.Fatal(olmOLMErr)
	}
	olmSpinner.Success("OLM installed successfully")

	olmWaitSpinner := spinner.New("Wait for OLM to be ready")
	_, _ = cfmt.Println("  run command : kubectl wait --for=condition=available deployment/olm-operator -n " + namespace + " --timeout=180s")
	olmWaitSpinner.Start("Wait for OLM to be ready")
	_, olmWaitErr := exec.Command("kubectl", "wait", "--for=condition=available", "deployment/olm-operator", "-n", namespace, "--timeout=180s").Output()
	if olmWaitErr != nil {
		olmWaitSpinner.Error("Failed to run command. Try running this command manually: kubectl wait --for=condition=available deployment/olm-operator -n " + namespace + " --timeout=180s")
		log.Fatal(olmWaitErr)
	}
	olmWaitSpinner.Success("OLM is ready")

	olmWaitCatalogSpinner := spinner.New("Wait for OLM Catalog to be ready")
	_, _ = cfmt.Println("  run command : kubectl wait --for=condition=available deployment/catalog-operator -n " + namespace + " --timeout=180s")
	olmWaitCatalogSpinner.Start("Wait for OLM Catalog to be ready")
	_, olmWaitCatalogErr := exec.Command("kubectl", "wait", "--for=condition=available", "deployment/catalog-operator", "-n", namespace, "--timeout=180s").Output()
	if olmWaitCatalogErr != nil {
		olmWaitCatalogSpinner.Error("Failed to run command. Try running this command manually: kubectl wait --for=condition=available deployment/catalog-operator -n " + namespace + " --timeout=180s")
		log.Fatal(olmWaitCatalogErr)
	}
	olmWaitCatalogSpinner.Success("OLM Catalog is ready")
}

func InstallMetrics() {
	installed, _ := exec.Command("kubectl", "get", "deployments.apps", "metrics-server", "-n", "kube-system").Output()
	if len(installed) > 0 {
		_, _ = cfmt.Println("{{✓ Metrics is already enabled}}::lightGreen")
		return
	}
	install := PromptLine("5) Install Kubernetes internal metrics service (required for HPA, Horizontal Pod Autoscaling)", "[y,n]", "y")
	if install != "y" {
		return
	}

	components := "https://raw.githubusercontent.com/kubero-dev/kubero-operator/main/deploy/metrics-server.yaml"
	_, installErr := exec.Command("kubectl", "apply", "-f", components).Output()

	if installErr != nil {
		fmt.Println("failed to install metrics server")
		log.Fatal(installErr)
	}
	_, _ = cfmt.Println("{{✓ Metrics server installed}}::lightGreen")
}

func InstallIngress() {
	ingressInstalled, _ := exec.Command("kubectl", "get", "ns", "ingress-nginx").Output()
	if len(ingressInstalled) > 0 {
		_, _ = cfmt.Println("{{✓ Ingress is already installed}}::lightGreen")
		return
	}

	ingressInstall := PromptLine("4) Install Ingress", "[y,n]", "y")
	if ingressInstall != "y" {
		return
	} else {
		if clusterType == "" {
			clusterType = SelectFromList("Which cluster type have you installed?", clusterTypeList, "")
		}

		prefill := "baremetal"
		switch clusterType {
		case "kind":
			prefill = "kind"
		case "linode":
			prefill = "cloud"
		case "gke":
			prefill = "cloud"
		case "scaleway":
			prefill = "scw"
		case "digitalocean":
			prefill = "do"
		}

		ingressProviderList := []string{"kind", "aws", "baremetal", "cloud", "do", "exoscale", "scw"}
		ingressProvider := SelectFromList("Provider [kind, aws, baremetal, cloud(Azure,Google,Oracle,Linode), do(digital ocean), exoscale, scw(scaleway)]", ingressProviderList, prefill)

		ingressSpinner := spinner.New("Install Ingress")
		URL := "https://raw.githubusercontent.com/kubernetes/ingress-nginx/controller-" + ingressControllerVersion + "/deploy/static/provider/" + ingressProvider + "/deploy.yaml"
		_, _ = cfmt.Println("  run command : kubectl apply -f " + URL)
		ingressSpinner.Start("Install Ingress")
		_, ingressErr := exec.Command("kubectl", "apply", "-f", URL).Output()
		if ingressErr != nil {
			ingressSpinner.Error("Failed to run command. Try running this command manually: kubectl apply -f " + URL)
			log.Fatal(ingressErr)
		}

		ingressSpinner.Success("Ingress installed successfully")
	}
}

func InstallKuberoOperator() {
	_, _ = cfmt.Println("\n  {{3) Install Kubero Operator}}::bold")

	kuberoInstalled, _ := exec.Command("kubectl", "get", "operator", "kubero-operator.operators").Output()
	if len(kuberoInstalled) > 0 {
		_, _ = cfmt.Println("{{✓ Kubero Operator is already installed}}::lightGreen")
		return
	}

	if installOlm {
		InstallKuberoOLMOperator()
	} else {
		InstallKuberoOperatorSlim()
	}
}

func InstallKuberoOLMOperator() {
	kuberoSpinner := spinner.New("Install Kubero Operator")
	_, _ = cfmt.Println("  run command : kubectl apply -f https://operatorhub.io/install/kubero-operator.yaml")
	kuberoSpinner.Start("Install Kubero Operator")
	_, kuberoErr := exec.Command("kubectl", "apply", "-f", "https://operatorhub.io/install/kubero-operator.yaml").Output()
	if kuberoErr != nil {
		fmt.Println("")
		kuberoSpinner.Error("Failed to run command to install the Operator. Try running this command manually: kubectl apply -f https://operatorhub.io/install/kubero-operator.yaml")
		log.Fatal(kuberoErr)
	}

	kuberoSpinner.UpdateMessage("Wait for Kubero Operator to be ready")
	var kuberoWait []byte
	for len(kuberoWait) == 0 {
		kuberoWait, _ = exec.Command("kubectl", "api-resources", "--api-group=application.kubero.dev", "--no-headers=true").Output()
		time.Sleep(1 * time.Second)
	}

	kuberoSpinner.Success("Kubero Operator installed successfully")
}

func InstallKuberoOperatorSlim() {

	kuberoSpinner := spinner.New("Install Kubero Operator")
	_, _ = cfmt.Println("  run command : kubectl apply -f https://raw.githubusercontent.com/kubero-dev/kubero-operator/main/deploy/operator.yaml")
	kuberoSpinner.Start("Install Kubero Operator")
	_, kuberoErr := exec.Command("kubectl", "apply", "-f", "https://raw.githubusercontent.com/kubero-dev/kubero-operator/main/deploy/operator.yaml").Output()
	if kuberoErr != nil {
		fmt.Println("")
		kuberoSpinner.Error("Failed to run command to install the Operator. Try running this command manually: kubectl apply -f https://raw.githubusercontent.com/kubero-dev/kubero-operator/main/deploy/operator.yaml")
		log.Fatal(kuberoErr)
	}

	kuberoSpinner.UpdateMessage("Wait for Kubero Operator CRD's to be installed")
	var kuberoWait []byte
	for len(kuberoWait) == 0 {
		// kubectl api-resources --api-group=application.kubero.dev --no-headers=true
		kuberoWait, _ = exec.Command("kubectl", "api-resources", "--api-group=application.kubero.dev", "--no-headers=true").Output()
		time.Sleep(1 * time.Second)
	}
	kuberoSpinner.UpdateMessage("Kubero Operator CRD's installed")

	time.Sleep(5 * time.Second)
	// kubectl wait --for=condition=available deployment/kubero -n kubero --timeout=180s
	kuberoSpinner.UpdateMessage("Wait for Kubero Operator to be ready")
	_, olmWaitErr := exec.Command("kubectl", "wait", "--for=condition=available", "deployment/kubero-operator-controller-manager", "-n", "kubero-operator-system", "--timeout=300s").Output()
	if olmWaitErr != nil {
		kuberoSpinner.Error("Failed to wait for Kubero UI to become ready")
		log.Fatal(olmWaitErr)
	}
	kuberoSpinner.Success("Kubero Operator installed successfully")

}

func InstallKubernetes() {
	kubernetesInstall := PromptLine("1) Create a kubernetes cluster", "[y,n]", "y")
	if kubernetesInstall != "y" {
		return
	}

	clusterType = SelectFromList("Select a Kubernetes provider", clusterTypeList, "")

	switch clusterType {
	case "scaleway":
		InstallScaleway()
	case "linode":
		InstallLinode()
	case "gke":
		InstallGKE()
	case "digitalocean":
		InstallDigitalOcean()
	case "kind":
		InstallKind()
	default:
		_, _ = cfmt.Println("{{✗ Unknown cluster type}}::red")
		os.Exit(1)
	}
}

func InstallKuberoUi() {

	ingressInstall := PromptLine("9) Install Kubero UI", "[y,n]", "y")
	if ingressInstall != "y" {
		return
	}

	CreateNamespace("kubero")

	kuberoSecretInstalled, _ := exec.Command("kubectl", "get", "secret", "kubero-secrets", "-n", "kubero").Output()
	if len(kuberoSecretInstalled) > 0 {
		_, _ = cfmt.Println("{{✓ Kubero Secret exists}}::lightGreen")
	} else {

		webhookSecret := PromptLine("Random string for your webhook secret", "", GetRandomString(20, ""))

		sessionKey := PromptLine("Random string for your session key", "", GetRandomString(20, ""))

		if argAdminUser == "" {
			argAdminUser = PromptLine("Admin User", "", "admin")
		}

		if argAdminPassword == "" {
			argAdminPassword = PromptLine("Admin Password", "", GetRandomString(12, ""))
		}

		if argApiToken == "" {
			argApiToken = PromptLine("Random string for admin API token", "", GetRandomString(20, ""))
		}

		var userDB []User
		userDB = append(userDB, User{Username: argAdminUser, Password: argAdminPassword, Insecure: true, ApiToken: argApiToken})
		userDBjson, _ := json.Marshal(userDB)
		userDBencoded := base64.StdEncoding.EncodeToString(userDBjson)

		createSecretCommand := exec.Command("kubectl", "create", "secret", "generic", "kubero-secrets",
			"--from-literal=KUBERO_WEBHOOK_SECRET="+webhookSecret,
			"--from-literal=KUBERO_SESSION_KEY="+sessionKey,
			"--from-literal=KUBERO_USERS="+userDBencoded,
		)

		githubConfigure := PromptLine("Configure Github", "[y,n]", "y")
		githubPersonalAccessToken := ""
		if githubConfigure == "y" {
			githubPersonalAccessToken = PromptLine("Github personal access token", "", "")
			createSecretCommand.Args = append(createSecretCommand.Args, "--from-literal=GITHUB_PERSONAL_ACCESS_TOKEN="+githubPersonalAccessToken)
		}

		giteaConfigure := PromptLine("Configure Gitea", "[y,n]", "n")
		giteaPersonalAccessToken := ""
		giteaBaseUrl := ""
		if giteaConfigure == "y" {
			giteaPersonalAccessToken = PromptLine("Gitea personal access token", "", "")
			giteaBaseUrl = PromptLine("Gitea URL", "http://localhost:3000", "")
			createSecretCommand.Args = append(createSecretCommand.Args, "--from-literal=GITEA_PERSONAL_ACCESS_TOKEN="+giteaPersonalAccessToken)
			createSecretCommand.Args = append(createSecretCommand.Args, "--from-literal=GITEA_BASEURL="+giteaBaseUrl)
		}

		gogsConfigure := PromptLine("Configure Gogs", "[y,n]", "n")
		gogsPersonalAccessToken := ""
		gogsBaseUrl := ""
		if gogsConfigure == "y" {
			gogsPersonalAccessToken = PromptLine("Gogs personal access token", "", "")
			gogsBaseUrl = PromptLine("Gogs URL", "http://localhost:3000", "")
			createSecretCommand.Args = append(createSecretCommand.Args, "--from-literal=GOGS_PERSONAL_ACCESS_TOKEN="+gogsPersonalAccessToken)
			createSecretCommand.Args = append(createSecretCommand.Args, "--from-literal=GOGS_BASEURL="+gogsBaseUrl)
		}

		gitlabConfigure := PromptLine("Configure Gitlab", "[y,n]", "n")
		gitlabPersonalAccessToken := ""
		gitlabBaseUrl := ""
		if gitlabConfigure == "y" {
			gitlabPersonalAccessToken = PromptLine("Gitlab personal access token", "", "")
			gitlabBaseUrl = PromptLine("Gitlab URL", "http://localhost:3080", "")
			createSecretCommand.Args = append(createSecretCommand.Args, "--from-literal=GITLAB_PERSONAL_ACCESS_TOKEN="+gitlabPersonalAccessToken)
			createSecretCommand.Args = append(createSecretCommand.Args, "--from-literal=GITLAB_BASEURL="+gitlabBaseUrl)
		}

		bitbucketConfigure := PromptLine("Configure Bitbucket", "[y,n]", "n")
		bitbucketUsername := ""
		bitbucketAppPassword := ""
		if bitbucketConfigure == "y" {
			bitbucketUsername = PromptLine("Bitbucket Username", "", "")
			bitbucketAppPassword = PromptLine("Bitbucket App Password", "", "")
			createSecretCommand.Args = append(createSecretCommand.Args, "--from-literal=BITBUCKET_USERNAME="+bitbucketUsername)
			createSecretCommand.Args = append(createSecretCommand.Args, "--from-literal=BITBUCKET_APP_PASSWORD="+bitbucketAppPassword)
		}

		createSecretCommand.Args = append(createSecretCommand.Args, "-n", "kubero")

		_, kuberoErr := createSecretCommand.Output()

		if kuberoErr != nil {
			_, _ = cfmt.Println("{{✗ Failed to run command to create the secrets.}}::red")
			log.Fatal(kuberoErr)
		} else {
			_, _ = cfmt.Println("{{✓ Kubero Secret created}}::lightGreen")
		}
	}

	kuberoUIInstalled, _ := exec.Command("kubectl", "get", "kuberoes.application.kubero.dev", "-n", "kubero").Output()
	if len(kuberoUIInstalled) > 0 {
		_, _ = cfmt.Println("{{✓ Kubero UI already installed}}::lightGreen")
	} else {
		installer := resty.New()

		installer.SetBaseURL("https://raw.githubusercontent.com")
		kf, _ := installer.R().Get("kubero-dev/kubero-operator/main/config/samples/application_v1alpha1_kubero.yaml")

		var kuberoUIConfig KuberoUIConfig
		_ = yaml.Unmarshal(kf.Body(), &kuberoUIConfig)

		if argDomain == "" {
			argDomain = PromptLine("Kubero UI Domain", "", "kubero.localhost")
		}
		kuberoUIConfig.Spec.Ingress.Hosts[0].Host = argDomain

		// Warn if domain contains kubero.net

		webhookDomain := argDomain
		if strings.Contains(argDomain, "kubero.localhost") {
			_, _ = cfmt.Println("{{⚠ kubero.localhost might not be reachable won't get any Webhooks. GitHub will fail to connect your pipeline. }}::yellow")
			webhookDomain = "webhook.local.kubero.net"
		}

		webhookURL := PromptLine("URL to which the webhooks should be sent (localhost fails with GitHub)", "", "https://"+webhookDomain+"/api/repo/webhooks")
		kuberoUIConfig.Spec.Kubero.WebhookURL = webhookURL

		kuberoUISsl := PromptLine("Enable SSL for the Kubero UI", "[y/n]", "y")
		if kuberoUISsl == "y" {

			clusterIssuer := PromptLine("Kubero UI ClusterIssuer", "", "letsencrypt-prod")
			kuberoUIConfig.Spec.Ingress.Annotations.KubernetesIoIngressClass = clusterIssuer
			kuberoUIConfig.Spec.Ingress.Annotations.KubernetesIoTlsAcme = "true"

			kuberoUIConfig.Spec.Ingress.TLS = []KuberoUITls{
				{
					Hosts:      []string{argDomain},
					SecretName: "kubero-tls",
				},
			}
		}

		kuberoUIRegistry := PromptLine("Enable BuildPipeline for Kubero (BETA)", "[y/n]", "n")
		if kuberoUIRegistry == "y" {
			kuberoUIConfig.Spec.Registry.Enabled = true

			kuberoUICreateRegistry := PromptLine("Create a local Registry for Kubero", "[y/n]", "n")
			if kuberoUICreateRegistry == "y" {
				kuberoUIConfig.Spec.Registry.Create = true

				kuberoUIRegistryStorage := PromptLine("Registry storage size", "", "10Gi")
				kuberoUIConfig.Spec.Registry.Storage = kuberoUIRegistryStorage

				storageClassList := GetAvailableStorageClasses()

				kuberoUIRegistryStorageClassName := SelectFromList("Registry storage class", storageClassList, "")
				kuberoUIConfig.Spec.Registry.StorageClassName = kuberoUIRegistryStorageClassName
			}

			kuberoUIRegistryHost := PromptLine("Registry", "[registry.kubero.mydomain.com]", "")
			kuberoUIConfig.Spec.Registry.Host = kuberoUIRegistryHost

			kuberoUIRegistrySubPath := PromptLine("SubPath (optional) ", "[example/foo/bar]", "")
			kuberoUIConfig.Spec.Registry.SubPath = kuberoUIRegistrySubPath

			kuberoUIConfig.Spec.Registry.Port = 443

			kuberoUIRegistryUsername := PromptLine("Registry username", "", "admin")
			kuberoUIConfig.Spec.Registry.Account.Username = kuberoUIRegistryUsername

			kuberoUIRegistryPassword := PromptLine("Registry password", "", GetRandomString(12, ""))
			kuberoUIConfig.Spec.Registry.Account.Password = kuberoUIRegistryPassword

			kuberoUIRegistryPasswordBytes, _ := bcrypt.GenerateFromPassword([]byte(kuberoUIRegistryPassword), 14)
			kuberoUIConfig.Spec.Registry.Account.Hash = string(kuberoUIRegistryPasswordBytes)
		}

		kuberoUIAudit := PromptLine("Enable Audit Logging", "[y/n]", "n")
		if kuberoUIAudit == "y" {
			kuberoUIConfig.Spec.Kubero.AuditLogs.Enabled = true

			storageClassList := GetAvailableStorageClasses()

			kuberoUIRegistryStorageClassName := SelectFromList("AuditLogs storage class", storageClassList, "")
			kuberoUIConfig.Spec.Kubero.AuditLogs.StorageClassName = kuberoUIRegistryStorageClassName

		}

		if monitoringInstalled {
			kuberoUIConfig.Spec.Prometheus.Enabled = true
			kuberoUIConfig.Spec.Prometheus.Endpoint = PromptLine("Prometheus URL", "", "http://kubero-prometheus-server")
		} else {
			kuberoUIConfig.Spec.Prometheus.Enabled = false
		}

		kuberoUIConsole := PromptLine("Enable Console Access to running containers", "[y/n]", "y")

		if kuberoUIConsole == "y" {
			kuberoUIConfig.Spec.Kubero.Config.Kubero.Console.Enabled = true
		}

		//kuberoUIConfig.Spec.Image.Tag = "v2.0.0-rc.8"

		if clusterType == "" {
			clusterType = SelectFromList("Which cluster type have you installed?", clusterTypeList, "")
		}

		if clusterType == "linode" ||
			clusterType == "digitalocean" ||
			clusterType == "scaleway" ||
			clusterType == "gke" {
			kuberoUIConfig.Spec.Ingress.ClassName = "nginx"
		}

		kuberoUIYaml, _ := yaml.Marshal(kuberoUIConfig)
		kuberoUIErr := os.WriteFile("kuberoUI.yaml", kuberoUIYaml, 0644)

		if kuberoUIErr != nil {
			fmt.Println(kuberoUIErr)
			return
		}

		_, olmInstallErr := exec.Command("kubectl", "apply", "-f", "kuberoUI.yaml", "-n", "kubero").Output()
		if olmInstallErr != nil {
			_, _ = cfmt.Println("{{✗ Failed to run command to install Kubero UI. Try running this command manually: kubectl apply -f kuberoUI.yaml -n kubero}}::red")
			return
		} else {
			e := os.Remove("kuberoUI.yaml")
			if e != nil {
				log.Fatal(e)
			}
			_, _ = cfmt.Println("{{✓ Kubero UI installed}}::lightGreen")
		}

		kuberoUISpinner := spinner.New("Wait for Kubero UI to be created")
		kuberoUISpinner.Start("Wait for Kubero UI to be created")

		var kuberoWait []byte
		for len(kuberoWait) == 0 {
			// kubectl get --ignore-not-found deployment kubero
			kuberoWait, _ = exec.Command("kubectl", "get", "--ignore-not-found", "deployment", "kubero", "-n", "kubero").Output()
			kuberoUISpinner.UpdateMessage("Waiting for Kubero UI to be created")
			time.Sleep(1 * time.Second)
		}

		kuberoUISpinner.UpdateMessage("Waiting for Kubero UI to be ready")

		time.Sleep(5 * time.Second)
		// kubectl wait --for=condition=available deployment/kubero -n kubero --timeout=180s
		_, olmWaitErr := exec.Command("kubectl", "wait", "--for=condition=available", "deployment/kubero", "-n", "kubero", "--timeout=300s").Output()
		if olmWaitErr != nil {
			kuberoUISpinner.Error("Failed to wait for Kubero UI to become ready")
			log.Fatal(olmWaitErr)
		}
		kuberoUISpinner.Success("Kubero UI is ready")
	}

}

func InstallMonitoring() {

	if PromptLine("7) Enable long-term metrics", "[y/n]", "y") == "y" {
		monitoringInstalled = true
	} else {
		monitoringInstalled = false
		return
	}

	CreateNamespace("kubero")

	spinnerObj := spinner.New("enable metrics")
	if PromptLine("7.1) Create local Prometheus instance", "[y/n]", "y") == "y" {
		URL := "https://raw.githubusercontent.com/kubero-dev/kubero-operator/main/config/samples/application_v1alpha1_kuberoprometheus.yaml"
		_, _ = cfmt.Println("  run command : kubectl apply -n kubero -f " + URL)
		spinnerObj.Start("Installing Prometheus")
		_, ingressErr := exec.Command("kubectl", "apply", "-n", "kubero", "-f", URL).Output()
		if ingressErr != nil {
			spinnerObj.Error("Failed to run command. Try running this command manually: kubectl apply -f " + URL)
			log.Fatal(ingressErr)
		}
		/*
			spinner.UpdateMessage("Waiting for Prometheus to be ready")

			time.Sleep(5 * time.Second)
			// kubectl wait --for=condition=available deployment/kubero -n kubero --timeout=180s
			_, olmWaitErr := exec.Command("kubectl", "wait", "--for=condition=available", "deployment/kubero-prometheus-server", "-n", "kubero", "--timeout=300s").Output()
			if olmWaitErr != nil {
				spinner.Error("Failed to wait for Prometheus to become ready")
				log.Fatal(olmWaitErr)
			}
		*/
		spinnerObj.Success("Prometheus installed successfully")
	}

	if PromptLine("7.2) Enable KubeMetrics", "[y/n]", "y") == "y" {
		_, _ = cfmt.Println("  run command : kubectl patch kuberoes kubero -n kubero --type=merge")
		spinnerObj.Start("Enabling Metrics")

		patch := `{
			"spec": {
				"prometheus": {
					"kube-state-metrics": {
						"enabled": true
					}
				}
			}
		}`

		_, patchResult := exec.Command("kubectl", "patch", "kuberoprometheuses", "kubero-prometheus", "-n", "kubero", "--type=merge", "-p", patch).Output()
		if patchResult != nil {
			spinnerObj.Error("Failed to patch the kubero prometheus CRD to enable kube metrics", patchResult.Error(), patch)
		}
		spinnerObj.Success("Metrics enabled successfully")

	}

	patch := `{
		"spec": {
		  "template": {
			"metadata": {
			  "annotations": {
				"prometheus.io/port": "10254",
				"prometheus.io/scrape": "true"
			  }
			},
			"spec": {
			  "containers": [
				{
				  "name": "controller",
				  "ports": [
					{
					  "containerPort": 10254,
					  "name": "prometheus",
					  "protocol": "TCP"
					}
				  ],
				  "args": [
					"/nginx-ingress-controller",
					"--election-id=ingress-nginx-leader",
					"--controller-class=k8s.io/ingress-nginx",
					"--ingress-class=nginx",
					"--configmap=$(POD_NAMESPACE)/ingress-nginx-controller",
					"--validating-webhook=:8443",
					"--validating-webhook-certificate=/usr/local/certificates/cert",
					"--validating-webhook-key=/usr/local/certificates/key",
					"--watch-ingress-without-class=true",
					"--enable-metrics=true",
					"--publish-status-address=localhost"
				  ]
				}
			  ]
			}
		  }
		}
	  }`
	_, ingressPatch := exec.Command("kubectl", "patch", "deployments.apps", "ingress-nginx-controller", "-n", "ingress-nginx", "-p", patch).Output()
	if ingressPatch != nil {
		_, _ = cfmt.Println("{{✗ Failed to patch the ingress controller. }}::red\nHere is a detailed information how to do it manually: https://github.com/kubernetes/ingress-nginx/blob/main/docs/user-guide/monitoring.md")
		//log.Fatal(ingressPatch)
	}

	patch = `{
		"spec": {
			"ports": [
				{
					"name": "prometheus",
					"nodePort": 31280,
					"port": 10254,
					"protocol": "TCP",
					"targetPort": "prometheus"
				}
			]
		}
	}`

	_, ingressPatch = exec.Command("kubectl", "patch", "svc", "ingress-nginx-controller", "-n", "ingress-nginx", "-p", patch).Output()
	if ingressPatch != nil {
		_, _ = cfmt.Println("{{✗ Failed to patch the ingress controller service. }}::red\nHere is a detailed information how to do it manually: https://github.com/kubernetes/ingress-nginx/blob/main/docs/user-guide/monitoring.md")
		//log.Fatal(ingressPatch)
	}

}

func InstallCertManager() {

	install := PromptLine("6) Install SSL CertManager", "[y,n]", "y")
	if install != "y" {
		return
	}

	if installOlm {
		InstallOLMCertManager()
	} else {
		InstallCertManagerSlim()
	}
}

func InstallCertManagerSlim() {

	kuberoUIInstalled, _ := exec.Command("kubectl", "get", "crd", "certificates.cert-manager.io").Output()
	if len(kuberoUIInstalled) > 0 {
		_, _ = cfmt.Println("{{✓ CertManager already installed}}::lightGreen")
		return
	}

	certManagerSpinner := spinner.New("Install Cert Manager")
	//certManagerUrl := "https://github.com/cert-manager/cert-manager/releases/download/v1.11.0/cert-manager.yaml"
	certManagerUrl := "https://github.com/cert-manager/cert-manager/releases/latest/download/cert-manager.yaml"
	_, _ = cfmt.Println("  run command : kubectl create -f " + certManagerUrl)
	certManagerSpinner.Start("Installing Cert Manager")
	_, certManagerErr := exec.Command("kubectl", "create", "-f", certManagerUrl).Output()
	if certManagerErr != nil {
		certManagerSpinner.Error("Failed to run command. Try running this command manually: kubectl create -f " + certManagerUrl)
		log.Fatal(certManagerErr)
	}

	certManagerSpinner.UpdateMessage("Waiting for Cert Manager to be ready")
	time.Sleep(10 * time.Second)
	_, certManagerWaitErr := exec.Command("kubectl", "wait", "--for=condition=available", "deployment/cert-manager-webhook", "-n", "cert-manager", "--timeout=180s", "-n", "cert-manager").Output()
	if certManagerWaitErr != nil {
		certManagerSpinner.Error("Failed to run command. Try running it manually: kubectl wait --for=condition=available deployment/cert-manager-webhook -n cert-manager --timeout=180s -n cert-manager")
		log.Fatal(certManagerWaitErr)
	}
	certManagerSpinner.Success("Cert Manager installed")

	InstallCertManagerClusterIssuer("cert-manager")

}

func InstallCertManagerClusterIssuer(namespace string) {

	installer := resty.New()

	installer.SetBaseURL("https://raw.githubusercontent.com")
	kf, _ := installer.R().Get("kubero-dev/kubero-cli/main/templates/certManagerClusterIssuer.prod.yaml")

	var certManagerClusterIssuer CertManagerClusterIssuer
	_ = yaml.Unmarshal(kf.Body(), &certManagerClusterIssuer)

	argCertManagerContact := PromptLine("6.1) Letsencrypt ACME contact email", "", "noreply@yourdomain.com")
	certManagerClusterIssuer.Spec.Acme.Email = argCertManagerContact

	clusterIssuer := PromptLine("6.2) ClusterIssuer Name", "", "letsencrypt-prod")
	certManagerClusterIssuer.Metadata.Name = clusterIssuer

	certManagerClusterIssuerYaml, _ := yaml.Marshal(certManagerClusterIssuer)
	certManagerClusterIssuerYamlErr := os.WriteFile("kuberoCertManagerClusterIssuer.yaml", certManagerClusterIssuerYaml, 0644)
	if certManagerClusterIssuerYamlErr != nil {
		fmt.Println(certManagerClusterIssuerYamlErr)
		return
	}

	_, certManagerClusterIssuerErr := exec.Command("kubectl", "apply", "-f", "kuberoCertManagerClusterIssuer.yaml", "-n", namespace).Output()
	if certManagerClusterIssuerErr != nil {
		_, _ = cfmt.Println("{{✗ Failed to create CertManager ClusterIssuer. Try running this command manually: kubectl apply -f kuberoCertManagerClusterIssuer.yaml -n cert-manager}}::red")
		return
	} else {
		e := os.Remove("kuberoCertManagerClusterIssuer.yaml")
		if e != nil {
			log.Fatal(e)
		}
		_, _ = cfmt.Println("{{✓ Cert Manager Cluster Issuer created}}::lightGreen")
	}
}

func InstallOLMCertManager() {

	certManagerInstalled, _ := exec.Command("kubectl", "get", "deployment", "cert-manager-webhook", "-n", "operators").Output()
	if len(certManagerInstalled) > 0 {
		_, _ = cfmt.Println("{{✓ Cert Manager already installed}}::lightGreen")
		return
	}

	certManagerSpinner := spinner.New("Install Cert Manager")
	_, _ = cfmt.Println("  run command : kubectl create -f https://operatorhub.io/install/cert-manager.yaml")
	certManagerSpinner.Start("Installing Cert Manager")
	_, certManagerErr := exec.Command("kubectl", "create", "-f", "https://operatorhub.io/install/cert-manager.yaml").Output()
	if certManagerErr != nil {
		certManagerSpinner.Error("Failed to run command. Try running this command manually: kubectl create -f https://operatorhub.io/install/cert-manager.yaml")
		log.Fatal(certManagerErr)
	}
	certManagerSpinner.Success("Cert Manager installed")

	certManagerSpinner = spinner.New("Wait for Cert Manager to be ready")
	certManagerSpinner.Start("installing Cert Manager")

	_, _ = cfmt.Println("\r  run command : kubectl wait --for=condition=available deployment/cert-manager-webhook -n cert-manager --timeout=180s -n operators")
	_, _ = cfmt.Println("\r  This might take a while. Time enough for a joke:")
	for i := 0; i < 4; i++ {
		TellAChucknorrisJoke()
		time.Sleep(15 * time.Second)
	}
	_, certManagerWaitErr := exec.Command("kubectl", "wait", "--for=condition=available", "deployment/cert-manager-webhook", "-n", "cert-manager", "--timeout=180s", "-n", "operators").Output()
	if certManagerWaitErr != nil {
		certManagerSpinner.Error("Failed to run command. Try running it manually: kubectl wait --for=condition=available deployment/cert-manager-webhook -n cert-manager --timeout=180s -n operators")
		log.Fatal(certManagerWaitErr)
	}
	certManagerSpinner.Success("Cert Manager is ready")

	InstallCertManagerClusterIssuer("default")
}

func InstallLinode() {
	// https://www.linode.com/docs/api/linode-kubernetes-engine-lke/#kubernetes-cluster-create
	// https://www.linode.com/docs/api/linode-kubernetes-engine-lke/#kubernetes-cluster-view
	// https://www.linode.com/docs/api/linode-kubernetes-engine-lke/#kubeconfig-view

	_, _ = cfmt.Println("{{⚠ Installing Kubernetes on Linode is currently beta state in kubero-cli}}::yellow")
	_, _ = cfmt.Println("{{  Please report if you run into errors}}::yellow")

	token := os.Getenv("LINODE_ACCESS_TOKEN")
	if token == "" {
		_, _ = cfmt.Println("{{✗ LINODE_ACCESS_TOKEN is not set}}::red")
		log.Fatal("missing LINODE_ACCESS_TOKEN")
	}

	api := resty.New().
		SetAuthScheme("Bearer").
		SetAuthToken(token).
		SetHeader("Accept", "application/json").
		SetHeader("Content-Type", "application/json").
		SetHeader("User-Agent", "kubero-cli/"+CliVersion).
		SetBaseURL("https://api.linode.com/v4/lke/clusters")

	var clusterConfig LinodeCreateClusterRequest
	clusterConfig.Label = PromptLine("Cluster Name", "", "kubero-"+strconv.Itoa(rand.Intn(1000)))
	clusterConfig.Region = PromptLine("Region", "[https://www.linode.com/global-infrastructure/]", "us-central") // TODO load the list of regions or point to e better document

	workerNodesCount, _ := strconv.Atoi(PromptLine("Worker Nodes Count", "", "3"))
	workerNodesType := PromptLine("Worker Nodes Type", "[https://www.linode.com/pricing/]", "g6-standard-2") // TODO load the list of types or point to e better document

	clusterConfig.K8SVersion = PromptLine("Kubernetes Version", "[1.25]", "1.25")
	clusterConfig.Tags = []string{"kubero"}
	clusterConfig.NodePools = []LinodeNodepool{
		{
			Type:  workerNodesType,
			Count: workerNodesCount,
		},
	}

	spinnerObj := spinner.New("Spin up a Linode Kubernetes Cluster")

	spinnerObj.Start("Create Linode Kubernetes Cluster")
	clusterResponse, _ := api.R().SetBody(clusterConfig).Post("")
	if clusterResponse.StatusCode() > 299 {
		fmt.Println()
		spinnerObj.Error("Failed to create Linode Kubernetes Cluster")
		log.Fatal(clusterResponse.String())
	}
	spinnerObj.Success("Linode Kubernetes Cluster created")

	var cluster LinodeCreateClusterResponse
	jsonUnmarshalErr := json.Unmarshal(clusterResponse.Body(), &cluster)
	if jsonUnmarshalErr != nil {
		log.Fatal(jsonUnmarshalErr)
		return
	}

	// According to the docs, the cluster is ready after 2-5 minutes.
	_, _ = cfmt.Println("{{  Wait for Linode Kubernetes Cluster to be ready}}::lightBlue")
	_, _ = cfmt.Println("{{  According to the docs this may take up to 7 minutes}}::lightBlue")
	_, _ = cfmt.Println("{{  Time for a coffee break and some Chuck Norris jokes.}}::lightBlue")
	spinnerObj.Start("Wait for Linode Kubernetes Cluster to be ready")

	var LinodeKubeconfig struct {
		Kubeconfig string `json:"kubeconfig"`
	}

	for i := 0; true; i++ {
		time.Sleep(15 * time.Second)
		r, _ := api.R().SetResult(&LinodeKubeconfig).Get("/" + strconv.Itoa(cluster.ID) + "/kubeconfig")
		if r.StatusCode() > 299 {
			TellAChucknorrisJoke()
		}
		if LinodeKubeconfig.Kubeconfig != "" {
			spinnerObj.Success("Linode Kubernetes Cluster is ready")
			break
		}
	}
	kubeconfig, err := base64.StdEncoding.DecodeString(LinodeKubeconfig.Kubeconfig)

	if err != nil {
		fmt.Println()
		spinnerObj.Error("Failed to decode kubeconfig")
		log.Fatal(err)
	}

	err = MergeKubeconfig(kubeconfig)
	if err != nil {
		fmt.Println()
		spinnerObj.Error("Failed to merge kubeconfig")
		log.Fatal(err)
	}

	spinnerObj.Success("Linode Kubernetes Cluster credentials set")

}

func InstallScaleway() {

	// create the cluster
	// https://api.scaleway.com/k8s/v1/regions/{region}/clusters/{cluster_id}/available-versions

	// check state of cluster
	// https://api.scaleway.com/k8s/v1/regions/{region}/clusters

	// get the kubeconfig
	// https://api.scaleway.com/k8s/v1/regions/{region}/clusters/{cluster_id}/kubeconfig

	// _, _ = cfmt.Println("{{⚠ Installing Kubernetes on Scaleway is currently beta state in kubero-cli}}::yellow")
	// _, _ = cfmt.Println("{{  Please report if you run into errors}}::yellow")

	var cluster ScalewayCreate
	/*
		cluster.ProjectID = os.Getenv("SCALEWAY_PROJECTID")
		if cluster.ProjectID == "" {
			_, _ = cfmt.Println("{{✗ SCALEWAY_PROJECTID is not set}}::red")
			log.Fatal("missing SCALEWAY_PROJECTID")
		}
	*/
	cluster.OrganizationID = os.Getenv("SCALEWAY_PROJECTID")

	token := os.Getenv("SCALEWAY_ACCESS_TOKEN")
	if token == "" {
		_, _ = cfmt.Println("{{✗ SCALEWAY_ACCESS_TOKEN is not set}}::red")
		log.Fatal("missing SCALEWAY_ACCESS_TOKEN")
	}

	api := resty.New().
		SetHeader("X-Auth-Token", token).
		SetHeader("Accept", "application/json").
		SetHeader("Content-Type", "application/json").
		SetHeader("User-Agent", "kubero-cli/"+CliVersion).
		SetBaseURL("https://api.scaleway.com/k8s/v1/regions")

	cluster.Name = PromptLine("Kubernetes Cluster Name", "", "kubero-"+strconv.Itoa(rand.Intn(1000)))

	regionsList := []string{"fr-par", "nl-ams", "pl-waw"}
	region := SelectFromList("Cluster Region", regionsList, "")

	versions := GetScalewayVersions(api, region)
	cluster.Version = SelectFromList("Kubernetes Version", versions, "")

	// TODO lets make this configurable if needed in the future
	cluster.Cni = "unknown_cni"
	cluster.Ingress = "unknown_ingress" // is marked as deprecated in the api but required for now
	/*
		TODO : not implemented yet, but prepare for it in the future
		cluster.AutoscalerConfig.Estimator = "unknown_estimator"
		cluster.AutoscalerConfig.Expander = "unknown_expander"
		cluster.AutoscalerConfig.ScaleDownUtilizationThreshold = 0.5
		cluster.AutoscalerConfig.MaxGracefulTerminationSec = 60
	*/
	cluster.AutoUpgrade.Enable = false
	cluster.AutoUpgrade.MaintenanceWindow.StartHour = 3
	cluster.AutoUpgrade.MaintenanceWindow.Day = "any"

	// TODO load the options from the api
	nodeType := PromptLine("Node Types", "[DEV1-M,DEV1-XL,START1-M]", "DEV1-M")

	clusterSize, _ := strconv.Atoi(PromptLine("Cluster Size", "[at least 3]", "3"))

	cluster.Pools = append(cluster.Pools, ScalewayNodePool{
		Name:             "default",
		NodeType:         nodeType,
		Autoscaling:      false,
		Size:             clusterSize,
		ContainerRuntime: "unknown_runtime",
		RootVolumeType:   "default_volume_type",
		//RootVolumeSize:   50,
	})

	//fmt.Printf("%+v\n", cluster)
	newCluster, _ := api.R().SetBody(cluster).Post(region + "/clusters")

	var clusterResponse ScalewayCreateResponse
	if newCluster.StatusCode() < 299 {
		jsonUnmarshalErr := json.Unmarshal(newCluster.Body(), &clusterResponse)
		if jsonUnmarshalErr != nil {
			_, _ = cfmt.Println("{{✗ Failed to create Scaleway Kubernetes cluster}}::red")
			return
		}
		_, _ = cfmt.Println("{{✓ Scaleway Kubernetes cluster created}}::lightGreen")
	} else {
		_, _ = cfmt.Println("{{✗ Scaleway Kubernetes Cluster creation failed}}::red")
		log.Fatal(string(newCluster.Body()))
	}

	spinnerObj := spinner.New()
	spinnerObj.Start("Waiting for cluster to be ready")
	for {
		clusterStatus, _ := api.R().Get(region + "/clusters/" + clusterResponse.ID)
		var clusterStatusResponse ScalewayCreateResponse
		jsonUnmarshalErr := json.Unmarshal(clusterStatus.Body(), &clusterStatusResponse)
		if jsonUnmarshalErr != nil {
			_, _ = cfmt.Println("{{✗ Failed to get Scaleway Kubernetes cluster status}}::red")
			return
		}
		if clusterStatusResponse.Status == "ready" {
			spinnerObj.Success("Scaleway Kubernetes Cluster is ready")
			break
		}
		time.Sleep(2 * time.Second)
	}

	k, _ := api.R().Get(region + "/clusters/" + clusterResponse.ID + "/kubeconfig")

	var scalewayKubeconfigResponse ScalewayKubeconfigResponse
	jsonUnmarshalErr := json.Unmarshal(k.Body(), &scalewayKubeconfigResponse)
	if jsonUnmarshalErr != nil {
		_, _ = cfmt.Println("{{✗ Failed to download kubeconfig}}::red")
		return
	}
	kubeconfig, _ := base64.StdEncoding.DecodeString(scalewayKubeconfigResponse.Content)

	err := MergeKubeconfig(kubeconfig)
	if err != nil {
		_, _ = cfmt.Println("{{✗ Failed to download kubeconfig}}::red")
		log.Fatal(err)
	} else {
		_, _ = cfmt.Println("{{✓ Kubeconfig downloaded}}::lightGreen")
	}

}

func InstallGKE() {
	// implememted with gcloud, since it is required for the download of the kubeconfig anyway

	// gcloud config list
	// gcloud config get project
	// gcloud container clusters create kubero-cluster-4 --region=us-central1-c
	// gcloud container clusters get-credentials kubero-cluster-4 --region=us-central1-c

	// https://cloud.google.com/kubernetes-engine/docs/reference/libraries#client-libraries-install-go
	// https://github.com/googleapis/google-cloud-go

	gcloudName := promptLine("Kubernetes Cluster Name", "", "kubero-"+strconv.Itoa(rand.Intn(1000)))
	gcloudRegion := promptLine("Region", "[https://cloud.google.com/compute/docs/regions-zones]", "us-central1-c")
	gcloudClusterVersion := promptLine("Cluster Version", "[https://cloud.google.com/kubernetes-engine/docs/release-notes-regular]", "1.23.8-gke.1900")

	spinner := spinner.New("Spin up a GKE cluster")
	spinner.Start("run command : gcloud container clusters create " + gcloudName + " --region=" + gcloudRegion + " --cluster-version=" + gcloudClusterVersion)
	_, err := exec.Command("gcloud", "container", "clusters", "create", gcloudName,
		"--region="+gcloudRegion,
		"--cluster-version="+gcloudClusterVersion).Output()
	if err != nil {
		fmt.Println()
		spinner.Error("Failed to run command. Try runnig this command manually and skip this step: 'gcloud container clusters create " + gcloudName + " --region=" + gcloudRegion + " --cluster-version=" + gcloudClusterVersion + "'")
		log.Fatal(err)
	}
	spinner.Success("GKE cluster started sucessfully")

	spinner.Start("Get credentials for the GKE cluster")
	_, err = exec.Command("gcloud", "container", "clusters", "get-credentials", gcloudName, "--region="+gcloudRegion).Output()
	if err != nil {
		fmt.Println()
		spinner.Error("Failed to run command. Try runnig this command manually and skip this step: 'gcloud container clusters get-credentials " + gcloudName + " --region=" + gcloudRegion + "'")
		log.Fatal(err)
	} else {
		spinner.Success("GKE cluster credentials set")
	}

}

func InstallKind() {

	if !checkBinary("kind") {
		log.Fatal("kind binary is not installed")
	}

	installer := resty.New()

	// get kind.yaml
	installer.SetBaseURL("https://raw.githubusercontent.com")
	kf, _ := installer.R().Get("/kubero-dev/kubero/main/kind.yaml")

	var kindConfig KindConfig
	yamlUnmarshalErr := yaml.Unmarshal(kf.Body(), &kindConfig)
	if yamlUnmarshalErr != nil {
		fmt.Println(yamlUnmarshalErr)
		return
	}

	// set cluster name
	kindConfig.Name = promptLine("Kind Cluster Name", "", "kubero-"+strconv.Itoa(rand.Intn(1000)))

	// select Kubernetes version
	kv, _ := installer.R().Get("/kubero-dev/kubero-cli/main/templates/kindVersions.yaml")
	var kindDefaults struct {
		AvailableKubernetesVersions []string `yaml:"availableKubernetesVersions"`
	}
	yamlUnmarshalBErr := yaml.Unmarshal(kv.Body(), &kindDefaults)
	if yamlUnmarshalBErr != nil {
		fmt.Println(yamlUnmarshalBErr)
		return
	}
	version := selectFromList("Kubernetes Version", kindDefaults.AvailableKubernetesVersions, "")

	kindConfig.Nodes[0].Image = "kindest/node:" + version

	if argPort == "" {
		argPort = promptLine("Local HTTP Port", "", "80")
	}
	kindConfig.Nodes[0].ExtraPortMappings[0].HostPort, _ = strconv.Atoi(argPort)

	if argPortSecure == "" {
		argPortSecure = promptLine("Local HTTPS Port", "", "443")
	}
	kindConfig.Nodes[0].ExtraPortMappings[1].HostPort, _ = strconv.Atoi(argPortSecure)

	kindConfigYaml, _ := yaml.Marshal(kindConfig)
	//fmt.Println("-------------- kind.yaml ---------------")
	//fmt.Println(string(kindConfigYaml))
	//fmt.Println("----------------------------------------")

	kindConfigErr := os.WriteFile("kind.yaml", kindConfigYaml, 0644)
	if kindConfigErr != nil {
		fmt.Println(kindConfigErr)
		return
	}

	kindSpinner := spinner.New("Spin up a local Kind cluster")
	_, _ = cfmt.Println("run command : kind create cluster --config kind.yaml")
	kindSpinner.Start("Creating Kind cluster")
	out, err := exec.Command("kind", "create", "cluster", "--config", "kind.yaml").Output()
	if err != nil {
		kindSpinner.Error("Failed to run command. Try running this command manually and skip this step : 'kind create cluster --config kind.yaml'")
		log.Fatal(err)
	}
	kindSpinner.Success("Kind cluster started successfully")

	fmt.Println(string(out))
}

func InstallDigitalOcean() {
	// https://docs.digitalocean.com/reference/api/api-reference/#operation/kubernetes_create_cluster

	_, _ = cfmt.Println("{{⚠ Installing Kubernetes on Digital Ocean is currently beta state in kubero-cli}}::yellow")
	_, _ = cfmt.Println("{{  Please report if you run into errors}}::yellow")

	token := os.Getenv("DIGITALOCEAN_ACCESS_TOKEN")
	if token == "" {
		_, _ = cfmt.Println("{{✗ DIGITALOCEAN_ACCESS_TOKEN is not set}}::red")
		log.Fatal("missing DIGITALOCEAN_ACCESS_TOKEN")
	}

	doApi := resty.New().
		SetAuthScheme("Bearer").
		SetAuthToken(token).
		SetHeader("Accept", "application/json").
		SetHeader("Content-Type", "application/json").
		SetHeader("User-Agent", "kubero-cli/"+CliVersion).
		SetBaseURL("https://api.digitalocean.com")

	var doConfig DigitalOceanKubernetesConfig
	doConfig.NodePools = []struct {
		Size  string `json:"size" gorm:"column:size"`
		Count int    `json:"count" gorm:"column:count"`
		Name  string `json:"name" gorm:"column:name"`
	}([]struct {
		Size  string `json:"size"`
		Count int    `json:"count"`
		Name  string `json:"name"`
	}{
		{
			Size:  "s-1vcpu-2gb",
			Count: 1,
			Name:  "worker-pool",
		},
	})

	kubernetesVersions, regions, sizes := getDigitaloceanOptions(doApi)

	doConfig.Name = promptLine("Kubernetes Cluster Name", "", "kubero-"+strconv.Itoa(rand.Intn(1000)))
	doConfig.Region = selectFromList("Cluster Region", regions, "")
	doConfig.Version = selectFromList("Cluster Version", kubernetesVersions, "")

	doConfig.NodePools[0].Size = selectFromList("Cluster Node Size", sizes, "")
	doConfig.NodePools[0].Count, _ = strconv.Atoi(promptLine("Cluster Node Count", "", "3"))

	kf, _ := doApi.R().
		SetBody(doConfig).
		Post("/v2/kubernetes/clusters")

	if kf.StatusCode() > 299 {
		fmt.Println(kf.String())
		_, _ = cfmt.Println("{{✗ failed to create digital ocean cluster}}::red")
		os.Exit(1)
	} else {
		_, _ = cfmt.Println("{{✓ digital ocean cluster created}}::lightGreen")
	}

	var doCluster DigitalOcean
	jsonUnmarshalErr := json.Unmarshal(kf.Body(), &doCluster)
	if jsonUnmarshalErr != nil {
		fmt.Println(jsonUnmarshalErr)
		return
	}

	doSpinner := spinner.New("Starting a kubernetes cluster on digital ocean")
	doSpinner.Start("Waiting for digital ocean cluster to be ready. This may take a few minutes. Time enough to get a coffee ☕")
	clusterID := doCluster.KubernetesCluster.ID

	for {
		time.Sleep(2 * time.Second)
		doWait, _ := doApi.R().
			Get("/v2/kubernetes/clusters/" + clusterID)

		if doWait.StatusCode() > 299 {
			fmt.Println(doWait.String())
			doSpinner.Error("Failed to create digital ocean cluster")
			continue
		} else {
			var doCluster DigitalOcean
			jsonUnmarshalBErr := json.Unmarshal(doWait.Body(), &doCluster)
			if jsonUnmarshalBErr != nil {
				fmt.Println(jsonUnmarshalBErr)
				return
			}
			if doCluster.KubernetesCluster.Status.State == "running" {
				doSpinner.Success("digital ocean cluster created")
				break
			}
		}
	}

	kubectl, _ := doApi.R().
		Get("v2/kubernetes/clusters/" + clusterID + "/kubeconfig")
	mergeKubeconfigErr := mergeKubeconfig(kubectl.Body())
	if mergeKubeconfigErr != nil {
		fmt.Println(mergeKubeconfigErr)
		return
	}

}
