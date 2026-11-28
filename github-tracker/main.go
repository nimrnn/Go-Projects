// arguments:
// 	- GitHub username
// 
// what should it do with the username:
// 	- fetch user's recent activity == https://api.github.com/users/<username>/events
// 	- print in the terminal

package main

import (
	"fmt"
	"net/http"
	"flag"
	"encoding/json"
	"os"
	"context"
	"io"
	"time"
)

type Options struct {
	Username		string
}

type Event struct {
	ID				string			`json:"id"`
	Type			string			`json:"type"`
	Actor			ActorDetails	`json:"actor"`
	Repo			RepoDetails		`json:"repo"`
	Payload			PayloadDetails	`json:"payload"`
	Public			bool			`json:"public"`
	CreatedAt		string			`json:"created_at"`
}

type ActorDetails struct {
	ID				int				`json:"id"`
	Login			string			`json:"login"`
	DisplayLogin	string			`json:"display_login"`
	GravatarID		string			`json:"gravatar_id"`
	Url				string			`json:"url"`
	AvatarUrl		string			`json:"avatar_url"`
}

type RepoDetails struct {
	ID				int				`json:"id"`
	Name			string			`json:"name"`
	Url				string			`json:"url"`
}

type PayloadDetails struct {
	RepositoryID	int				`json:"repository_id"`
	PushID			int				`json:"push_id"`
	Ref				string			`json:"ref"`
	Head			string			`json:"head"`
	Before			string			`json:"before"`
}

func parseFlags(args []string, stderr io.Writer) (Options, error) {
	var o Options

	fs := flag.NewFlagSet("github-tracker", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fs.PrintDefaults()
	}

	fs.StringVar(&o.Username, "username", "", "GitHub username")

	if err := fs.Parse(args); err != nil {
		return Options{}, fmt.Errorf("parse flags: %w", err)
	}

	return o, nil
}

func (o *Options) validate() error {
	if o.Username == "" {
		return fmt.Errorf("username is required.")
	}

	return nil
}

func (o *Options) retrieveEvents() error {
	client := &http.Client{Timeout: 10 * time.Second}
	
	endpoint := "https://api.github.com/users/" + o.Username + "/events"

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	req.Header.Set("User-Agent", "github-tracker")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("request failed with status: %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	}

	bytes, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return fmt.Errorf("read response body: %w", err)
	}

	events, err := parseEvents(bytes)
	if err != nil {
		return err
	}

	if len(events) == 0 {
		return fmt.Errorf("no activities retrieved from the API")
	}

	fmt.Println("== GitHub Activities Tracker ==\n")
	for i, value := range events {
		fmt.Printf("%d. %s\t\t%s\t\t%s\t\t%s\t\t%d\n", i+1,value.CreatedAt, value.Type, value.Repo.Name, value.Payload.Ref, value.Payload.PushID)
	}

	return nil
}

func parseEvents(response []byte) ([]Event, error) {
	var e []Event

	if err := json.Unmarshal(response, &e); err != nil {
		return nil, fmt.Errorf("parse json: %w", err)
	}

	return e, nil
}

func run(args []string, stderr io.Writer) error {
	o, err := parseFlags(args, stderr)
	if err != nil {
		return err
	}

	if err := o.validate(); err != nil {
		return err
	}

	return o.retrieveEvents()
}

func main() {
	if err := run(os.Args[1:], os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
