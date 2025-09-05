package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/Contrast-Security-OSS/go-test-bench/internal/common"
	"github.com/Contrast-Security-OSS/go-test-bench/pkg/servestd"
)

// DefaultAddr is where we listen if not overridden with '-addr' flag
const DefaultAddr = "localhost:8080"

func main() {
	// set up command line flags
	flag.StringVar(&servestd.Pd.Addr, "addr", DefaultAddr, "listen on this `host:port`")
	flag.BoolVar(&common.Verbose, "v", true, "increase verbosity")
	flag.Parse()

	servestd.Setup()

	// create a custom HTTP server with timeouts to mitigate resource exhaustion attacks
	srv := &http.Server{
		Addr:              servestd.Pd.Addr,
		Handler:           nil, // default http.DefaultServeMux
		ReadHeaderTimeout: 15 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	log.Fatal(srv.ListenAndServe())
}
