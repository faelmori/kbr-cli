package kuberoApiCmd

import (
	"fmt"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
	kbrApi "kubero/bkp/kuberoApi"
	"kubero/pkg/api"
	"os"
	"strconv"
)

func Execute() {
	var baseURL, bearerToken string

	cliCmd := &cobra.Command{
		Use:   "kuberoApi",
		Short: "Kubero API",
		Long:  `Kubero API`,
	}

	cliCmd.PersistentFlags().StringVarP(&baseURL, "baseURL", "b", "http://localhost:8080", "Base URL")
	cliCmd.PersistentFlags().StringVarP(&bearerToken, "bearerToken", "t", "", "Bearer Token")

	cliCmd.AddCommand(
		&cobra.Command{
			Use:   "list",
			Short: "List",
			Long:  `List`,
			Run: func(cmd *cobra.Command, args []string) {
				kbrObj := kbrApi.NewKuberoClient(baseURL, bearerToken)
				pipelineReqList, pipelineReqListErr := kbrObj.GetPipelines()
				if pipelineReqListErr != nil {
					fmt.Println(pipelineReqListErr)
					os.Exit(1)
				}
				if pipelineReqList == nil {
					fmt.Println("No pipelines found")
					os.Exit(0)
				}
				if pipelineReqList.StatusCode() != 200 {
					fmt.Println("Error fetching pipelines: ", pipelineReqList.Status())
					os.Exit(1)
				}
				pipelineList := pipelineReqList.Result().(*[]api.PipelineCRD)
				table := tablewriter.NewWriter(os.Stdout)
				table.SetHeader([]string{"Name", "Language", "Domain", "Deployment Strategy", "Review Apps"})
				for _, pipeline := range *pipelineList {
					table.Append([]string{pipeline.Spec.Name, pipeline.Spec.Buildpack.Language, pipeline.Spec.Domain, pipeline.Spec.DeploymentStrategy, strconv.FormatBool(pipeline.Spec.ReviewApps)})
				}
				table.Render()
			},
		},
	)
}
