package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	profilarr "github.com/vidurb/profilarr/terraform-provider-profilarr/internal/provider"
)

var version string = "0.1.1"

func main() {
	var debug bool

	flag.BoolVar(&debug, "debug", false, "set to true to run the provider with support for debuggers like delve")
	flag.Parse()

	opts := providerserver.ServeOpts{
		Address: "registry.terraform.io/vidurb/profilarr",
		Debug:   debug,
	}

	err := providerserver.Serve(context.Background(), func() provider.Provider { return profilarr.New(version) }, opts)

	if err != nil {
		log.Fatal(err.Error())
	}
}
