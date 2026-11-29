package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type Project struct {
	Img   *string `json:"logo"`
	Title string  `json:"title"`
	URL   string  `json:"url"`
	Text  string  `json:"text"`
}

var out = os.Stdout
var client = http.Client{}

func main() {
	projs := []Project{}
	for _, project := range projects {
		text := getDesp(project)
		img := getLogo(project)

		proj := Project{
			Title: project,
			URL:   "github.com/Ankumeah/" + project,
			Text:  text,
			Img:   img,
		}

		projs = append(projs, proj)
	}

	if err := json.NewEncoder(out).Encode(projs); err != nil {
		fmt.Printf("Error writing json: %v\n", err)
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

func getLogo(project string) *string {
	resp, err := client.Get("https://raw.githubusercontent.com/Ankumeah/" + project + "/refs/heads/master/logo.png")
	if err != nil {
		fmt.Printf("Error getting logo: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		if err != nil {
			fmt.Printf("Error reading logo: %v\n", err)
			os.Exit(1)
		}

		return new("https://raw.githubusercontent.com/Ankumeah/" + project + "/refs/heads/master/logo.png")
	} else if resp.StatusCode == http.StatusNotFound {
		return nil
	} else {
		fmt.Printf("Error getting repo: %v\n", err)
		os.Exit(1)
		return nil // Make the compiler shut up
	}
}
