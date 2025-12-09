package main

import (
	"log/slog"
	"net/http"
	"web_health_check/links"
	"web_health_check/middleware"
	"web_health_check/pdf"
)

func main() {
	mux := http.NewServeMux()

	linksService, err := links.NewService()
	if err != nil {
		panic(err)
	}

	linksHandler, err := links.NewHandler(linksService)
	if err != nil {
		panic(err)
	}

	pdfHandler, err := pdf.NewHandler(linksService)
	if err != nil {
		panic(err)
	}

	mux.Handle("POST /links", middleware.LoggerMiddleware(http.HandlerFunc(linksHandler.HandleLinks)))
	mux.Handle("POST /links/pdf", middleware.LoggerMiddleware(http.HandlerFunc(pdfHandler.HandlePdfLinks)))
	mux.Handle("GET /links/pdf/{id}", middleware.LoggerMiddleware(http.HandlerFunc(pdfHandler.HandlePdfById)))

	const host = "127.0.0.1:8080"
	slog.Info("starting server", slog.String("host", host))
	err = http.ListenAndServe(host, mux)
	if err != nil {
		panic(err)
	}
}
