package app

import (
	"fmt"
	"github.com/go-resty/resty/v2"
	"github.com/spf13/viper"
	"gorm.io/gorm"
	"kubero/internal/domain"
	api2 "kubero/pkg/api"
)

var (
	outputFormat             string
	force                    bool
	repoSimpleList           []string
	client                   *resty.Request
	apiObj                   *api2.KuberoClient
	contextSimpleList        []string
	currentInstanceName      string
	instanceList             map[string]Instance
	instanceNameList         []string
	currentInstance          Instance
	CliVersion               string
	pipelineConfig           *viper.Viper
	credentialsConfig        *viper.Viper
	db                       *gorm.DB
	pipelineName             string
	stageName                string
	appName                  string
	argAdminPassword         string
	argAdminUser             string
	argDomain                string
	argApiToken              string
	argPort                  string
	argPortSecure            string
	clusterType              string
	argComponent             string
	installOlm               bool
	monitoringInstalled      bool
	ingressControllerVersion = "v1.10.0"
	clusterTypeList          = []string{"kind", "linode", "scaleway", "gke", "digitalocean"}
)

type AppService struct {
	repo domain.AppRepository
}

func (s *AppService) CreateApp(app *domain.App) error {
	return s.repo.Create(app)
}

func NewAppService(repo domain.AppRepository) *AppService {
	return &AppService{repo: repo}
}

func SetCurrentInstance(instanceName string) {
	currentInstanceName = instanceName
	currentInstance = instanceList[instanceName]
	viper.Set("currentInstance", instanceName)
	writeConfigErr := viper.WriteConfig()
	if writeConfigErr != nil {
		fmt.Println("Failed to save configuration:", writeConfigErr)
		return
	}
}

func DeleteInstanceForm() {
	instanceName := SelectFromList("Select an instance to delete", instanceNameList, "")

	delete(instanceList, instanceName)
	viper.Set("instances", instanceList)
	writeConfigErr := viper.WriteConfig()
	if writeConfigErr != nil {
		fmt.Println("Failed to save configuration:", writeConfigErr)
		return
	}

}
