// wemo speaks to the Wemo plugs on this network; the command is internal/cli.
package main

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/mycophonic/primordium/app"
	"github.com/mycophonic/primordium/app/shutdown"
	"go.farcloser.world/xhttp"

	"github.com/duncanite/go-wemo/internal/cli"
)

// requestTimeout bounds one request to a plug; a plug answers in well
// under a second on its own network, and a setup-mode plug in a few.
const requestTimeout = 15 * time.Second

func main() {
	app.Main(&app.Options{Name: "wemo"}, func(ctx context.Context) error {
		// The plugs speak plain HTTP and nothing else.
		// A plug's redirect is not followed: it would send a request,
		// its arguments with it, wherever the plug points.
		client := &http.Client{
			Transport:     xhttp.NewTransport(xhttp.Config{Cleartext: true}),
			Timeout:       requestTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		}

		env := cli.Environment{Args: os.Args[1:], Out: os.Stdout, Err: os.Stderr, Client: client}

		if code := cli.Run(ctx, env); code != cli.ExitOK {
			return shutdown.ExitError(code)
		}

		return nil
	})
}
