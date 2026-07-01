// Command openapi exports the Huma-generated OpenAPI document without starting
// the server or connecting to PostgreSQL.
package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"

	"gin_demo/internal/router"

	"github.com/gin-gonic/gin"
)

func main() {
	format := flag.String("format", "json", "output format: json or yaml")
	version := flag.String("version", "3.1", "OpenAPI version: 3.1 or 3.0")
	output := flag.String("output", "", "output file (defaults to openapi.<format>)")
	flag.Parse()

	if *format != "json" && *format != "yaml" {
		fatalf("unsupported format %q; use json or yaml", *format)
	}
	if *version != "3.1" && *version != "3.0" {
		fatalf("unsupported version %q; use 3.1 or 3.0", *version)
	}

	path := "/openapi."
	if *version == "3.0" {
		path = "/openapi-3.0."
	}
	path += *format

	gin.SetMode(gin.ReleaseMode)
	gin.DefaultWriter = io.Discard
	engine := router.New(nil)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, path, nil)
	engine.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		fatalf("generate document: HTTP %d: %s", recorder.Code, recorder.Body.String())
	}

	filename := *output
	if filename == "" {
		filename = "openapi."
		if *version == "3.0" {
			filename = "openapi-3.0."
		}
		filename += *format
	}
	if err := os.WriteFile(filename, recorder.Body.Bytes(), 0o644); err != nil {
		fatalf("write %s: %v", filename, err)
	}

	fmt.Printf("generated %s (%s)\n", filename, *version)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
