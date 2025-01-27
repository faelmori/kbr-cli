package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/spf13/viper"
	api2 "kubero/pkg/api"
	"log"
	"os"
	"reflect"
)

var buildPacksSimpleList []string

func LoadPipelineConfig(pipelineName string) *viper.Viper {

	baseDir := GetIACBaseDir()
	dir := baseDir + "/" + pipelineName

	pipelineConfig := viper.New()
	pipelineConfig.SetConfigName("pipeline") // name of config file (without extension)
	pipelineConfig.SetConfigType("yaml")     // REQUIRED if the config file does not have the extension in the name
	pipelineConfig.AddConfigPath(dir)        // path to look for the config file in
	readInConfigErr := pipelineConfig.ReadInConfig()
	if readInConfigErr != nil {
		fmt.Println("Error: ", "Unable to read config file")
		return nil
	}

	return pipelineConfig
}

func LoadLocalPipeline(pipelineName string) api2.PipelineCRD {

	pipelineConfig := LoadPipelineConfig(pipelineName)

	var pipelineCRD api2.PipelineCRD

	pipelineConfigUnmarshalErr := pipelineConfig.Unmarshal(&pipelineCRD)
	if pipelineConfigUnmarshalErr != nil {
		fmt.Println("Error: ", "Unable to unmarshal config file")
		return api2.PipelineCRD{}
	}

	return pipelineCRD
}

func LoadAllLocalPipelines() PipelinesConfigsList {
	pipelines := GetAllLocalPipelines()

	//var pipelinesConfigsList pipelinesConfigsList
	pipelinesConfigsList := make(PipelinesConfigsList)

	for _, pipeline := range pipelines {
		pipelinesConfigsList[pipeline] = LoadLocalPipeline(pipeline)
	}

	return pipelinesConfigsList

}

func LoadConfigs(pipelineName string) {
	baseDir := GetIACBaseDir()
	dir := baseDir + "/" + pipelineName
	pipelineConfig = viper.New()
	pipelineConfig.SetConfigName("pipeline")
	pipelineConfig.SetConfigType("yaml")
	pipelineConfig.AddConfigPath(dir)
	readInConfigErr := pipelineConfig.ReadInConfig()
	if readInConfigErr != nil {
		fmt.Println("Error while loading pipeline config file:", readInConfigErr)
		return
	}
}

func LoadCLIConfig() {
	dir := GetGitdir()
	repoConfig := viper.New()
	repoConfig.SetConfigName("kubero")
	repoConfig.SetConfigType("yaml")
	repoConfig.AddConfigPath(dir)
	repoConfig.ConfigFileUsed()
	errCred := repoConfig.ReadInConfig()

	viper.SetDefault("api.url", "http://default:2000")
	viper.SetConfigName("kubero")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("/etc/kubero/")
	viper.AddConfigPath("$HOME/.kubero/")
	err := viper.ReadInConfig()

	if err != nil && errCred != nil {
		var configFileNotFoundError viper.ConfigFileNotFoundError
		if errors.As(err, &configFileNotFoundError) {
			fmt.Println("No config file found; using defaults")
		} else {
			fmt.Println("Error while loading config file:", err)
			return
		}
	}

	viperUnmarshalErr := viper.UnmarshalKey("instances", &instanceList)
	if viperUnmarshalErr != nil {
		fmt.Println("Error while unmarshalling instances:", viperUnmarshalErr)
		return
	}
	for instanceName, instance := range instanceList {
		instance.Name = instanceName
		instance.ConfigPath = viper.ConfigFileUsed()
		instanceList[instanceName] = instance
	}

	var repoInstancesList map[string]Instance
	unmarshalKeyErr := repoConfig.UnmarshalKey("instances", &repoInstancesList)
	if unmarshalKeyErr != nil {
		fmt.Println("Error while unmarshalling instances:", unmarshalKeyErr)
		return
	}
	for instanceName, repoInstance := range repoInstancesList {
		repoInstance.Name = instanceName
		repoInstance.ConfigPath = repoConfig.ConfigFileUsed()
		instanceList[instanceName] = repoInstance
	}

	currentInstanceName = viper.GetString("currentInstance")
	for instanceName, instance := range instanceList {
		instance.Name = instanceName
		instanceNameList = append(instanceNameList, instanceName)
		if instanceName == currentInstanceName {
			currentInstance = instance
		}
	}
}

func LoadCredentials() {
	credentialsConfig = viper.New()
	credentialsConfig.SetConfigName("credentials")
	credentialsConfig.SetConfigType("yaml")
	credentialsConfig.AddConfigPath("/etc/kubero/")
	credentialsConfig.AddConfigPath("$HOME/.kubero/")
	err := credentialsConfig.ReadInConfig()
	if err != nil {
		fmt.Println("Error while loading credentialsConfig file:", err)
	}
}

func LoadRepositories() {
	res, err := apiObj.GetRepositories()
	if res == nil {
		fmt.Println("Error: Can't reach Kubero API. Make sure, you are logged in.")
		os.Exit(1)
	}
	if res.StatusCode() != 200 {
		fmt.Println("Error:", res.StatusCode(), "Can't reach Kubero API. Make sure, you are logged in.")
		os.Exit(1)
	}
	if err != nil {
		fmt.Println("Error: Unable to load repositories")
		fmt.Println(err)
		os.Exit(1)
	}
	var availRep Repositories
	jsonUnmarshalErr := json.Unmarshal(res.Body(), &availRep)
	if jsonUnmarshalErr != nil {
		fmt.Println("Error: Unable to load repositories")
		return
	}
	t := reflect.TypeOf(availRep)
	repoSimpleList = make([]string, t.NumField())
	for i := range repoSimpleList {
		if reflect.ValueOf(availRep).Field(i).Bool() {
			repoSimpleList[i] = t.Field(i).Name
		}
	}
}

func LoadContexts() {
	cont, _ := apiObj.GetContexts()
	var contexts Contexts
	jsonUnmarshalErr := json.Unmarshal(cont.Body(), &contexts)
	if jsonUnmarshalErr != nil {
		fmt.Println("Error: Unable to load contexts")
		return
	}
	for _, context := range contexts {
		contextSimpleList = append(contextSimpleList, context.Name)
	}
}

func LoadBuildpacks() {
	b, _ := apiObj.GetBuildpacks()

	var buildPacks BuildPacks
	json.Unmarshal(b.Body(), &buildPacks)

	for _, buildPack := range buildPacks {
		buildPacksSimpleList = append(buildPacksSimpleList, buildPack.Name)
	}

	//buildPacks = []string{"java", "node", "python", "ruby", "php"}
}

func LoadLocalApp(pipelineName string, stageName string, appName string) api2.AppCRD {

	appConfig := LoadAppConfig(pipelineName, stageName, appName)

	var appCRD api2.AppCRD

	appConfigUnmarshalErr := appConfig.Unmarshal(&appCRD)
	if appConfigUnmarshalErr != nil {
		log.Fatal(appConfigUnmarshalErr)
		return api2.AppCRD{}
	}

	return appCRD
}

func LoadAppConfig(pipelineName string, stageName string, appName string) *viper.Viper {

	baseDir := GetIACBaseDir()
	dir := baseDir + "/" + pipelineName + "/" + stageName

	appConfig := viper.New()
	appConfig.SetConfigName(appName)
	appConfig.SetConfigType("yaml")
	appConfig.AddConfigPath(dir)
	readInConfigErr := appConfig.ReadInConfig()
	if readInConfigErr != nil {
		log.Fatal(readInConfigErr)
		return nil
	}

	return appConfig
}
