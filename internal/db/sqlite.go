package db

import (
	"database/sql"
	"log"
	"os"
	"sort"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

func Connect(path string) *sql.DB {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		log.Fatalf("Cannot open database: %v", err)
	}

	if err = db.Ping(); err != nil {
		log.Fatalf("Cannot ping to database: %v", err)
	}

	files, err := os.ReadDir("migrations")
	if err != nil {
		log.Fatalf("Unexcepted error during load migrations dir: %v", err)
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].Name() < files[j].Name()
	})

	for _, entry := range files {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			content, err := os.ReadFile("migrations/" + entry.Name())
			if err != nil {
				log.Fatalf("Unexcepted error during execute migrations: %v", err)
			}

			_, err = db.Exec(string(content))
			if err != nil {
				log.Fatalf("error executing migration %s: %v", entry.Name(), err)
			}
		}
	}

	return db
}
