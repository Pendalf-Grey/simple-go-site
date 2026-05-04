package main

import (
	"fmt"
	"log"
	"net/http"
)

const html = `<!doctype html>
<html lang="ru">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Go Site</title>
  <style>
    body { margin: 0; min-height: 100vh; display: grid; place-items: center; font-family: Arial, sans-serif; background: #eefaf4; color: #1e2f27; }
    main { max-width: 680px; padding: 48px 24px; text-align: center; }
    h1 { margin: 0 0 12px; font-size: clamp(36px, 7vw, 68px); }
    p { margin: 0; font-size: 20px; line-height: 1.5; }
  </style>
</head>
<body>
  <main>
    <h1>Go Site</h1>
    <p>Простой одностраничный сайт на Go.</p>
  </main>
</body>
</html>`

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, html)
	})

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
