package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	trackerhttp "github.com/PithomLabs/tracker/internal/http"
	"github.com/PithomLabs/tracker/internal/mcp"
	"github.com/PithomLabs/tracker/internal/web"
)

func runServe(root string, args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", "127.0.0.1:8099", "listen address (localhost only)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	srv := &http.Server{Addr: *addr, Handler: trackerhttp.New(svc, web.DistFS()).Handler()}
	go func() {
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, os.Interrupt)
		<-ch
		_ = srv.Shutdown(context.Background())
	}()
	fmt.Println("serving on", *addr)
	return srv.ListenAndServe()
}

func runMCPServe(root string, args []string) error {
	fs := flag.NewFlagSet("mcp-serve", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	return mcp.NewServer(svc).Run(context.Background(), &sdk.StdioTransport{})
}
