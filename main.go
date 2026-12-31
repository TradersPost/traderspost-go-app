// The app: main connects it to TradersPost and run is where it starts.
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"

	"github.com/TradersPost/traderspost-go-sdk"
)

func main() {
	log.SetFlags(0)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	// Reads TRADERSPOST_TOKEN, and TRADERSPOST_BASE_URL and TRADERSPOST_GATEWAY_URL for another server than the real one.
	client, err := traderspost.NewClientFromEnv()
	if err == nil {
		err = run(ctx, client, os.Stdout)
	}
	if err != nil {
		log.Fatalf("TradersPost: %v", err)
	}
}

func run(ctx context.Context, client *traderspost.Client, out io.Writer) error {
	account, err := client.Account.Get(ctx)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Connected to TradersPost as %s.\n", account.Name)

	// Your app starts here.

	return nil
}
