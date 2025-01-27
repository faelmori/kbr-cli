package app

import (
	"bufio"
	"fmt"
	"github.com/AlecAivazis/survey/v2"
	"github.com/go-resty/resty/v2"
	"github.com/i582/cfmt/cmd/cfmt"
	"os"
	"strings"
)

func PromptWarning(msg string) {
	_, _ = cfmt.Println("{{\n⚠️   " + msg + ".\n}}::yellow")
}

func PromptLine(question, options, def string) string {
	if def != "" && force {
		_, _ = cfmt.Printf("\n{{?}}::green %s %s : {{%s}}::cyan\n", question, options, def)
		return def
	}
	reader := bufio.NewReader(os.Stdin)
	_, _ = cfmt.Printf("\n{{?}}::green|bold {{%s %s}}::bold {{%s}}::cyan : ", question, options, def)
	text, _ := reader.ReadString('\n')
	text = strings.TrimSpace(text)
	if text == "" {
		text = def
	}
	return text
}

func SelectFromList(question string, options []string, def string) string {
	_, _ = cfmt.Println("")
	if def != "" && force {
		_, _ = cfmt.Printf("\n{{?}}::green %s : {{%s}}::cyan\n", question, def)
		return def
	}
	prompt := &survey.Select{
		Message: question,
		Options: options,
	}
	askOneErr := survey.AskOne(prompt, &def)
	if askOneErr != nil {
		fmt.Println("Error while selecting:", askOneErr)
		return ""
	}
	return def
}

func ConfirmationLine(question, def string) bool {
	confirmation := PromptLine(question, "[y,n]", def)
	if confirmation != "y" {
		_, _ = cfmt.Println("{{\n✗ Aborted\n}}::red")
		os.Exit(0)
		return false
	}
	return true
}

func FinalMessage() {
	_, _ = cfmt.Println(`

    ,--. ,--.        ,--.
    |  .'   /,--.,--.|  |-.  ,---. ,--.--. ,---.
    |  .   ' |  ||  || .-. '| .-. :|  .--'| .-. |
    |  |\   \'  ''  '| '-' |\   --.|  |   ' '-' '
    '--' '--' '----'  '---'  '----''--'    '---'

    Documentation:
    https://docs.kubero.dev
    `)

	protocol := "https"
	if argPort == "80" {
		protocol = "http"
	}
	_, _ = cfmt.Println(`
    Your Kubero UI :{{
    URL : ` + protocol + "://" + argDomain + ":" + argPort + `
    User: ` + argAdminUser + `
    Pass: ` + argAdminPassword + `}}::lightBlue
	`)

	_, _ = cfmt.Println("\n\n    {{Done - you can now login to your Kubero UI}}::lightGreen\n\n ")

}

func TellAChucknorrisJoke() {
	jokesApi := resty.New().
		SetHeader("Accept", "application/json").
		SetHeader("Content-Type", "application/json").
		SetHeader("User-Agent", "kubero-cli/"+CliVersion).
		SetBaseURL("https://api.chucknorris.io/jokes/random")

	joke, _ := jokesApi.R().Get("?category=dev")
	var jokeResponse JokeResponse
	_ = json.Unmarshal(joke.Body(), &jokeResponse)
	_, _ = cfmt.Println("\r{{  " + jokeResponse.Value + "       }}::gray")
}
