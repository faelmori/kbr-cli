package app

import (
	"bytes"
	"fmt"
	"github.com/i582/cfmt/cmd/cfmt"
	"log"
	"os"
	"os/exec"
)

func CheckAllBinaries() {
	_, _ = cfmt.Println("\n  Check for required binaries")
	if !CheckBinary("kubectl") {
		_, _ = cfmt.Println("{{✗ kubectl is not installed}}::red")
	} else {
		_, _ = cfmt.Println("{{✓ kubectl is installed}}::lightGreen")
	}

	if !CheckBinary("kind") {
		_, _ = cfmt.Println("{{⚠ kind is not installed}}::yellow (only required if you want to install a local kind cluster)")
	} else {
		_, _ = cfmt.Println("{{✓ kind is installed}}::lightGreen")
	}

	if !CheckBinary("gcloud") {
		_, _ = cfmt.Println("{{⚠ gcloud is not installed}}::yellow (only required if you want to install a GKE cluster)")
	} else {
		_, _ = cfmt.Println("{{✓ gcloud is installed}}::lightGreen")
	}
}

func CheckBinary(binary string) bool {
	_, err := exec.LookPath(binary)
	return err == nil
}

func CheckCluster() {
	var outb, errb bytes.Buffer

	clusterInfo := exec.Command("kubectl", "cluster-info")
	clusterInfo.Stdout = &outb
	clusterInfo.Stderr = &errb
	err := clusterInfo.Run()
	if err != nil {
		fmt.Println(errb.String())
		fmt.Println(outb.String())
		log.Fatal("command failed : kubectl cluster-info")
	}
	fmt.Println(outb.String())

	out, _ := exec.Command("kubectl", "config", "get-contexts").Output()
	fmt.Println(string(out))

	clusterSelect := promptLine("Is the CURRENT cluster the one you wish to install Kubero?", "[y,n]", "y")
	if clusterSelect == "n" {
		os.Exit(0)
	}
}

func CheckKuberoOperator() {
	cmdOut, _ := exec.Command("kubectl", "get", "deployments.apps", "-n", "kubero-operator-system").Output()
	_, _ = cfmt.Print(string(cmdOut))

	_, _ = cfmt.Println("{{\nKubero Operator Image}}::bold")
	cmdOut, _ = exec.Command("kubectl", "get", "deployment", "kubero-operator-controller-manager", "-o=jsonpath={$.spec.template.spec.containers[:1].image}", "-n", "kubero-operator-system").Output()
	_, _ = cfmt.Print(string(cmdOut))
	_, _ = cfmt.Println("")
}

func CheckKuberoUI() {
	cmdOut, _ := exec.Command("kubectl", "get", "deployments.apps", "-n", "kubero").Output()
	_, _ = cfmt.Print(string(cmdOut))

	_, _ = cfmt.Println("{{\nKubero UI Ingress}}::bold")
	cmdOut, _ = exec.Command("kubectl", "get", "ingress", "-n", "kubero").Output()
	_, _ = cfmt.Print(string(cmdOut))

	_, _ = cfmt.Println("{{\nKubero UI Secrets}}::bold")
	cmdOut, _ = exec.Command("kubectl", "get", "secrets", "-n", "kubero").Output()
	_, _ = cfmt.Print(string(cmdOut))

	_, _ = cfmt.Println("{{\nKubero UI Image}}::bold")
	cmdOut, _ = exec.Command("kubectl", "get", "deployment", "kubero", "-o=jsonpath={$.spec.template.spec.containers[:1].image}", "-n", "kubero").Output()
	_, _ = cfmt.Print(string(cmdOut))
	_, _ = cfmt.Println("")
}

func CheckCertManager() {
	cmdOut, _ := exec.Command("kubectl", "get", "deployments.apps", "-n", "cert-manager").Output()
	_, _ = cfmt.Print(string(cmdOut))

	_, _ = cfmt.Println("{{\nCert Manager Cluster Issuers}}::bold")
	cmdOut, _ = exec.Command("kubectl", "get", "clusterissuers.cert-manager.io").Output()
	_, _ = cfmt.Print(string(cmdOut))
}
