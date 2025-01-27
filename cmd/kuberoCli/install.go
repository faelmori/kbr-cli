package kuberoCli

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/i582/cfmt/cmd/cfmt"
	"github.com/leaanthony/spinner"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"golang.org/x/crypto/bcrypt"
	"gopkg.in/yaml.v3"
	"k8s.io/client-go/tools/clientcmd"
)

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Create a Kubernetes cluster and install all required components for kubero",
	Long: `This command will create a kubernetes cluster and install all required components 
for kubero on any kubernetes cluster.

required binaries:
 - kubectl
 - kind (optional)`,
	Run: func(cmd *cobra.Command, args []string) {
		rand.New(rand.NewSource(time.Now().UnixNano()))

		CheckAllBinaries()

		switch argComponent {
		case "metrics":
			InstallMetrics()
			return
		case "certManager":
			InstallCertManager()
			return
		case "olm":
			InstallOLM()
			return
		case "kubero-operator":
			InstallKuberoOperator()
			return
		case "kubero-ui":
			InstallKuberoUi()
			return
		case "ingress":
			InstallIngress()
			return
		case "monitoring":
			InstallMonitoring()
			return
		case "kubernetes":
			InstallKubernetes()
			CheckCluster()
			return
		case "":
			PrintInstallSteps()
			InstallKubernetes()     // 1
			CheckCluster()          //
			InstallOLM()            // 2
			InstallKuberoOperator() // 3
			InstallIngress()        // 4
			InstallMetrics()        // 5
			InstallCertManager()    // 6
			InstallMonitoring()     // 7
			InstallKuberoUi()       // 8
			WriteCLIConfig()        // 9
			PrintDNSinfo()
			FinalMessage()
			return
		default:
			return
		}
	},
}

var argAdminPassword string
var argAdminUser string
var argDomain string
var argApiToken string
var argPort string
var argPortSecure string
var clusterType string
var argComponent string
var installOlm bool
var monitoringInstalled bool
var ingressControllerVersion = "v1.10.0"

var clusterTypeList = []string{"kind", "linode", "scaleway", "gke", "digitalocean"}

func init() {
	installCmd.Flags().StringVarP(&argComponent, "component", "c", "", "install component (kubernetes,olm,ingress,metrics,certManager,kubero-operator,monitoring,kubero-ui)")
	installCmd.Flags().StringVarP(&argAdminUser, "user", "u", "", "Admin username for the kubero UI")
	installCmd.Flags().StringVarP(&argAdminPassword, "user-password", "U", "", "Password for the admin user")
	installCmd.Flags().StringVarP(&argApiToken, "apiToken", "a", "", "API token for the admin user")
	installCmd.Flags().StringVarP(&argPort, "port", "p", "", "Kubero UI HTTP port")
	installCmd.Flags().StringVarP(&argPortSecure, "securePort", "P", "", "Kubero UI HTTPS port")
	installCmd.Flags().StringVarP(&argDomain, "domain", "d", "", "Domain name for the kubero UI")
	cliCmd.AddCommand(installCmd)

	installOlm = false
	monitoringInstalled = false
}
