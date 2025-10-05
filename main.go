package main

import (
	"database/sql"
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"path"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

type TestItem struct {
	TestField1 string `json:"test_field1"`
}

//go:embed FrontEnd/dist/*
var embeddedFiles embed.FS

func initDB() *sql.DB {
	db, err := sql.Open("sqlite3", "./app.db")
	if err != nil {
		log.Fatal("Failed to open database:", err)
	}

	createTable := `
    CREATE TABLE IF NOT EXISTS test (
        test_field1 TEXT NOT NULL
    );`

	_, err = db.Exec(createTable)
	db.Exec("INSERT INTO test (test_field1) VALUES (?)", "TESTVALUE")
	if err != nil {
		log.Fatal("Failed to create table:", err)
	}

	return db
}

func main() {
	// Create a sub-filesystem rooted at FrontEnd/dist
	content, err := fs.Sub(embeddedFiles, "FrontEnd/dist")
	if err != nil {
		log.Fatal(err)
	}

	// Serve static files
	fileServer := http.FileServer(http.FS(content))

	http.HandleFunc("/api/test", func(w http.ResponseWriter, r *http.Request) {
		db := initDB()
		defer db.Close()

		rows, err := db.Query("SELECT test_field1 FROM test")
		if err != nil {
			http.Error(w, "Database query failed", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var results []TestItem
		for rows.Next() {
			var item TestItem
			if err := rows.Scan(&item.TestField1); err != nil {
				http.Error(w, "Row scan failed", http.StatusInternalServerError)
				return
			}
			results = append(results, item)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(results)
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		requestPath := path.Clean(r.URL.Path)
		trimmedPath := strings.TrimPrefix(requestPath, "/")

		// Try to open the requested file
		f, err := content.Open(trimmedPath)
		if err == nil {
			f.Close()
			fileServer.ServeHTTP(w, r)
			return
		}

		// Serve index.html from embedded FS
		data, err := fs.ReadFile(content, "index.html")
		if err != nil {
			http.Error(w, "index.html not found", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusOK)
		w.Write(data)
	})

	log.Println("Serving embedded React app with routing on http://localhost:4000")
	log.Fatal(http.ListenAndServe(":4000", nil))
}
