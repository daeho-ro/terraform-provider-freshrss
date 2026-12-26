package main

//go:generate go run ./internal/docgen

import (
	"context"
	"log"

	"github.com/daeho-ro/terraform-provider-freshrss/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

var version = "dev"

func main() {
	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: provider.Address,
	})
	if err != nil {
		log.Fatal(err)
	}
}
