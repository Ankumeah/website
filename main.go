package main

import (
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
)

type Project struct {
	Img   template.URL
	Title string
	URL   string
	Text  string
}

var out = os.Stdout
var client = http.Client{}

//go:embed no-logo.png
var noLogo []byte

//go:embed logo.png
var logo []byte

//go:embed styles.css
var styles []byte

var noLogoBase64 = "data:image/png;base64," + base64.StdEncoding.EncodeToString(noLogo)
var logoBase64 = "data:image/png;base64," + base64.StdEncoding.EncodeToString(logo)

func main() {
	index, err := template.ParseFiles("index.tmpl")
	if err != nil {
		fmt.Printf("Error parsing file: %v\n", err)
		os.Exit(1)
	}

	projs := []Project{}
	for _, project := range projects {
		text := getDesp(project)
		img := getLogo(project)

		proj := Project{
			Title: project,
			URL:   "github.com/Ankumeah/" + project,
			Text:  text,
			Img:   template.URL(img),
		}

		projs = append(projs, proj)
	}

	if err := index.Execute(
		out,
		struct {
			Projects []Project
			Styles   template.CSS
			Logo     template.URL
		}{
			projs,
			template.CSS(styles),
			template.URL(logoBase64),
		},
	); err != nil {
		fmt.Printf("Error executing file: %v\n", err)
		os.Exit(1)
	}
}

func getDesp(project string) string {
	resp, err := client.Get("https://api.github.com/repos/Ankumeah/" + project)
	if err != nil {
		fmt.Printf("Error getting repo: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("Error getting repo: %s\n", string(body))
		os.Exit(1)
	}

	body := struct {
		Description string `json:"description"`
	}{}

	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		fmt.Printf("Error decoding repo response: %v\n", err)
		os.Exit(1)
	}

	return body.Description
}

func getLogo(project string) (logo string) {
	resp, err := client.Get("https://raw.githubusercontent.com/Ankumeah/" + project + "/refs/heads/master/logo.png")
	if err != nil {
		fmt.Printf("Error getting logo: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			fmt.Printf("Error reading logo: %v\n", err)
			os.Exit(1)
		}

		logo = "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)
	case http.StatusNotFound:
		logo = noLogoBase64
	default:
		fmt.Printf("Error getting repo: %v\n", err)
		os.Exit(1)
	}

	return
}
