package app

import (
	"encoding/json"
	"fmt"
	"github.com/go-git/go-billy/v5/osfs"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/cache"
	"github.com/go-git/go-git/v5/storage/filesystem"
	"github.com/go-resty/resty/v2"
	"github.com/i582/cfmt/cmd/cfmt"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/viper"
	"golang.org/x/exp/rand"
	api2 "kubero/pkg/api"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func AppsList() {

	pipelineResp, _ := apiObj.GetPipelineApps(pipelineName)

	var pl Pipeline
	jsonUnmarshalErr := json.Unmarshal(pipelineResp.Body(), &pl)
	if jsonUnmarshalErr != nil {
		log.Fatal(jsonUnmarshalErr)
		return
	}

	for _, phase := range pl.Phases {
		if !phase.Enabled {
			continue
		}
		_, _ = cfmt.Print("\n")

		_, _ = cfmt.Println("{{  " + strings.ToUpper(phase.Name) + "}}::bold|white" + " (" + phase.Context + ")")

		table := tablewriter.NewWriter(os.Stdout)
		table.SetHeader([]string{
			"Name",
			"Phase",
			"Pipeline",
			"Repository",
			"Domain",
		})
		table.SetBorder(false)

		for _, app := range phase.Apps {
			table.Append([]string{
				app.Name,
				app.Phase,
				app.Pipeline,
				app.Gitrepo.CloneURL + ":" +
					app.Gitrepo.DefaultBranch,
				app.Domain,
			})
		}

		PrintCLI(table, pipelineResp)
	}
}

func GetAllRemoteApps() []string {
	apps, _ := apiObj.GetApps()
	var appShortList []appShort
	jsonUnmarshalErr := json.Unmarshal(apps.Body(), &appShortList)
	if jsonUnmarshalErr != nil {
		log.Fatal(jsonUnmarshalErr)
		return nil
	}

	var appsList []string
	for _, app := range appShortList {
		if pipelineName != "" && app.Pipeline != pipelineName {
			continue
		}
		if stageName != "" && app.Phase != stageName {
			continue
		}
		if appName != "" && app.Name != appName {
			continue
		}
		appsList = append(appsList, app.Name)
	}

	return appsList
}

func GetAllLocalApps() []string {

	baseDir := GetIACBaseDir()
	dir := baseDir + "/" + pipelineName + "/" + stageName

	var appsList []string
	appFiles, err := os.ReadDir(dir)
	if err != nil {
		log.Fatal(err)
	}

	for _, appFileName := range appFiles {

		// remove the .yaml extension
		appName := strings.TrimSuffix(appFileName.Name(), ".yaml")

		a := LoadLocalApp(pipelineName, stageName, appName)
		if a.Kind == "KuberoApp" && a.Metadata.Name != "" {
			appsList = append(appsList, a.Metadata.Name)
		}
	}
	return appsList
}

func GetScalewayVersions(api *resty.Client, region string) []string {
	token := os.Getenv("SCALEWAY_ACCESS_TOKEN")
	if token == "" {
		_, _ = cfmt.Println("{{✗ SCALEWAY_ACCESS_TOKEN is not set}}::red")
		log.Fatal("missing SCALEWAY_ACCESS_TOKEN")
	}

	versionsR, _ := api.R().Get(region + "/versions")

	var versionsResponse ScalewayVersionsResponse
	jsonUnmarshalErr := json.Unmarshal(versionsR.Body(), &versionsResponse)
	if jsonUnmarshalErr != nil {
		_, _ = cfmt.Println("{{✗ Failed to get Scaleway Kubernetes versions}}::red")
		return nil
	}

	var versions []string
	for _, v := range versionsResponse.Versions {
		versions = append(versions, v.Name)
	}

	return versions
}

func GetAvailableStorageClasses() []string {
	var storageClasses []string
	storageClassesRaw, _ := exec.Command("kubectl", "get", "storageClasses", "-o", "json").Output()
	var storageClassesList StorageClassesList
	_ = json.Unmarshal(storageClassesRaw, &storageClassesList)
	for _, storageClass := range storageClassesList.Items {
		storageClasses = append(storageClasses, storageClass.Metadata.Name)
	}
	return storageClasses
}

func GetGithubVersionList(repository string, limit int) []string {

	githubapi := resty.New().
		SetHeader("Accept", "application/json").
		SetHeader("Content-Type", "application/json").
		SetHeader("User-Agent", "kubero-cli/"+CliVersion).
		SetBaseURL("https://api.github.com/repos/")

	tags, _ := githubapi.R().Get(repository + "/tags")
	var versions []GithubVersion
	_ = json.Unmarshal(tags.Body(), &versions)

	var versionList []string
	versionList = make([]string, 0)

	for _, version := range versions {
		if limit == 0 || len(versionList) < limit {
			versionList = append(versionList, version.Name)
		}
	}

	return versionList
}

func GetRandomString(length int, chars string) string {
	if chars == "" {
		chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!+?._-%"
	}
	var letterRunes = []rune(chars)

	b := make([]rune, length)
	rand.New(rand.NewSource(uint64(time.Now().UnixNano())))

	for i := range b {
		b[i] = letterRunes[rand.Intn(len(letterRunes))]
	}
	return string(b)
}

func GetDigitaloceanOptions(api *resty.Client) ([]string, []string, []string) {
	token := os.Getenv("DIGITALOCEAN_ACCESS_TOKEN")
	if token == "" {
		_, _ = cfmt.Println("{{✗ DIGITALOCEAN_ACCESS_TOKEN is not set}}::red")
		log.Fatal("missing DIGITALOCEAN_ACCESS_TOKEN")
	}

	optionsResponse, err := api.R().Get("/v2/kubernetes/options")
	if err != nil {
		_, _ = cfmt.Println("{{✗ failed to get digitalocean options}}::red")
		log.Fatal(err)
	}

	var versionsResponse DigitaloceanOptions
	jsonUnmarshalErr := json.Unmarshal(optionsResponse.Body(), &versionsResponse)
	if jsonUnmarshalErr != nil {
		fmt.Println(jsonUnmarshalErr)
		return nil, nil, nil
	}

	var versions []string
	for _, v := range versionsResponse.Options.Versions {
		versions = append(versions, v.Slug)
	}

	var regions []string
	for _, v := range versionsResponse.Options.Regions {
		regions = append(regions, v.Slug)
	}

	var sizes []string
	for _, v := range versionsResponse.Options.Sizes {
		sizes = append(sizes, v.Slug)
	}

	return versions, regions, sizes
}

func GetGitRemote() string {
	gitdir := GetGitdir() + "/.git"
	fs := osfs.New(gitdir)
	s := filesystem.NewStorageWithOptions(fs, cache.NewObjectLRUDefault(), filesystem.Options{KeepDescriptors: true})
	r, err := git.Open(s, fs)
	if err == nil {
		remotes, _ := r.Remotes()
		return remotes[0].Config().URLs[0]
	}
	return ""
}

func GetGitdir() string {
	wd, _ := os.Getwd()
	path := strings.Split(wd, "/")
	for i := len(path); i >= 0; i-- {
		subPath := strings.Join(path[:i], "/")
		fileInfo, err := os.Stat(subPath + "/.git")
		if err == nil && fileInfo.IsDir() {
			return subPath
		}
	}
	return ""
}

func GetIACBaseDir() string {
	basePath := "."
	if currentInstance.IacBaseDir == "" {
		currentInstance.IacBaseDir = ".kubero"
		basePath += "/" + currentInstance.IacBaseDir
	}
	gitdir := GetGitdir()
	if gitdir != "" {
		basePath = gitdir + "/" + currentInstance.IacBaseDir
	}
	if _, err := os.Stat(basePath); os.IsNotExist(err) {
		_, _ = cfmt.Println("{{Creating directory}}::yellow " + basePath)
		mkDirAllErr := os.MkdirAll(basePath, 0755)
		if mkDirAllErr != nil {
			fmt.Println("Error while creating directory:", mkDirAllErr)
			return ""
		}
	}
	return basePath
}

func GetAllRemotePipelines() []string {
	var pipelinesList PipelinesList

	res, err := apiObj.GetPipelines()
	if err != nil {
		fmt.Println("Error: ", "Unable to load pipelines")
		fmt.Println(err)
		os.Exit(1)
	}

	unmarshalErr := json.Unmarshal(res.Body(), &pipelinesList)
	if unmarshalErr != nil {
		fmt.Println("Error: ", "Unable to decode response")
		return nil
	}

	var pipelines []string
	pipelines = make([]string, 0)

	for _, pipeline := range pipelinesList.Items {
		pipelines = append(pipelines, pipeline.Name)
	}

	return pipelines
}

func GetAllLocalPipelines() []string {

	baseDir := GetIACBaseDir()
	dir := baseDir + "/" + pipelineName

	var pipelineNames []string
	pipelineNames = make([]string, 0)

	files, err := os.ReadDir(dir)
	if err != nil {
		log.Fatal(err)
	}

	for _, f := range files {
		if f.IsDir() {
			if _, err := os.Stat(dir + "/" + f.Name() + "/pipeline.yaml"); err == nil {
				pipelineNames = append(pipelineNames, f.Name())
			}
		}
	}

	return pipelineNames
}

func GetPipelinePhases(pipelineConfig *viper.Viper) []string {
	var phases []string

	//pipelineConfig := getPipelineConfig(pipelineName)

	phasesList := pipelineConfig.GetStringSlice("spec.phases")

	for p := range phasesList {
		enabled := pipelineConfig.GetBool("spec.phases." + strconv.Itoa(p) + ".enabled")
		if enabled {
			phases = append(phases, pipelineConfig.GetString("spec.phases."+strconv.Itoa(p)+".name"))
		}
	}
	return phases
}

func FetchPipeline(pipelineName string) {
	confirmation := PromptLine("Do you want to fetch the pipeline '"+pipelineName+"'?", "[y,n]", "y")
	if confirmation == "y" {
		_, _ = cfmt.Println("{{Fetching pipeline}}::yellow " + pipelineName)

		var pipeline api2.PipelineCRD

		pipeline.APIVersion = "application.kubero.dev/v1alpha1"
		pipeline.Kind = "KuberoPipeline"
		pipeline.Spec.Name = pipelineName
		pipeline.Metadata.Name = appName

		p, pipelineErr := apiObj.GetPipeline(pipelineName)

		if pipelineErr != nil {
			if p == nil {
				_, _ = cfmt.Println("{{ERROR:}}::red Pipeline '" + pipelineName + "' not found ")
				os.Exit(1)
			}
			if p.StatusCode() == 404 {
				_, _ = cfmt.Println("{{ERROR:}}::red Pipeline '" + pipelineName + "' not found ")
				os.Exit(1)
			}
			fmt.Println(pipelineErr)
			os.Exit(1)
		}

		jsonUnmarshalErr := json.Unmarshal(p.Body(), &pipeline.Spec)
		if jsonUnmarshalErr != nil {
			fmt.Println(jsonUnmarshalErr)
			return
		}
		WritePipelineYaml(pipeline)

	} else {
		return
	}
}

func FetchApp(appName string, stageName string, pipelineName string) {

	confirmation := PromptLine("Do you want to fetch the app '"+appName+"' from '"+pipelineName+"'?", "[y,n]", "y")
	if confirmation == "y" {
		_, _ = cfmt.Println("{{Fetching app}}::yellow " + appName + "")
	} else {
		_, _ = cfmt.Println("{{Aborted}}::red")
		return
	}

	var app api2.AppCRD
	app.APIVersion = "application.kubero.dev/v1alpha1"
	app.Kind = "KuberoApp"

	app.Spec.Pipeline = pipelineName
	app.Spec.Phase = stageName
	app.Spec.Name = appName
	app.Metadata.Name = appName

	a, appErr := apiObj.GetApp(pipelineName, stageName, appName)

	if appErr != nil {
		if a == nil {
			_, _ = cfmt.Println("{{ERROR:}}::red App '" + appName + "' not found ")
			os.Exit(1)
		}
		if a.StatusCode() == 404 {
			_, _ = cfmt.Println("{{ERROR:}}::red App '" + appName + "' not found ")
			os.Exit(1)
		}
		fmt.Println(appErr)
		os.Exit(1)
	}

	jsonUnmarshalErr := json.Unmarshal(a.Body(), &app)
	if jsonUnmarshalErr != nil {
		fmt.Println(jsonUnmarshalErr)
		return
	}

	WriteAppYaml(app)

}

func FetchAllPipelines() {
	confirmation := PromptLine("Are you sure you want to fetch all pipelines?", "[y,n]", "n")
	if confirmation == "y" {
		_, _ = cfmt.Println("{{Fetching all pipelines}}::yellow")
	} else {
		_, _ = cfmt.Println("{{Aborted}}::red")
		return
	}
}
