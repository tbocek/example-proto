package main

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"time"

	_ "github.com/lib/pq"
)

type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type Cursor struct {
	CreatedAt time.Time `json:"created_at"`
	ID        string    `json:"id"`
}

type Response struct {
	Users       []User `json:"users"`
	HasNextPage bool   `json:"has_next_page"`
	EndCursor   string `json:"end_cursor,omitempty"`
}

func encodeCursor(c Cursor) string {
	data, _ := json.Marshal(c)
	return base64.StdEncoding.EncodeToString(data)
}

func decodeCursor(s string) (Cursor, error) {
	var c Cursor
	data, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return c, err
	}
	return c, json.Unmarshal(data, &c)
}

func getUsers(db *sql.DB, after string, limit int) (Response, error) {
	var resp Response
	var createdAt *time.Time
	var id *string

	if after != "" {
		cursor, err := decodeCursor(after)
		if err != nil {
			return resp, err
		}
		createdAt = &cursor.CreatedAt
		id = &cursor.ID
	}

	rows, err := db.Query(`
		SELECT id, name, created_at FROM users
		WHERE ($1::timestamp IS NULL) OR (created_at, id) < ($1, $2)
		ORDER BY created_at DESC, id DESC
		LIMIT $3
	`, createdAt, id, limit+1)
	if err != nil {
		return resp, err
	}
	defer rows.Close()

	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.CreatedAt); err != nil {
			return resp, err
		}
		resp.Users = append(resp.Users, u)
	}

	resp.HasNextPage = len(resp.Users) > limit
	if resp.HasNextPage {
		resp.Users = resp.Users[:limit]
	}

	if len(resp.Users) > 0 {
		last := resp.Users[len(resp.Users)-1]
		resp.EndCursor = encodeCursor(Cursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}

	return resp, nil
}

func main() {
	// Get database URL from environment
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:password@localhost:5432/postgres?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Wait for DB
	for i := 0; i < 10; i++ {
		if err := db.Ping(); err == nil {
			break
		}
		time.Sleep(time.Second)
	}
	if err := db.Ping(); err != nil {
		log.Fatal("Failed to connect to database after retries:", err)
	}
	log.Println("Connected to database")

	// HTML UI
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		after := r.URL.Query().Get("after")
		limitStr := r.URL.Query().Get("limit")
		limit := 10
		if l, _ := strconv.Atoi(limitStr); l > 0 && l <= 50 {
			limit = l
		}

		resp, err := getUsers(db, after, limit)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!DOCTYPE html>
<html>
<head>
    <title>Cursor Pagination</title>
    <style>
        body { font-family: sans-serif; max-width: 900px; margin: 50px auto; padding: 20px; }
        a, button { padding: 8px 16px; margin: 5px; text-decoration: none; background: #007bff; color: white; border: none; cursor: pointer; display: inline-block; }
        a:hover, button:hover { background: #0056b3; }
        table { width: 100%; border-collapse: collapse; margin: 20px 0; }
        th, td { padding: 10px; text-align: left; border-bottom: 1px solid #ddd; }
        th { background: #f0f0f0; }
        .cursor { font-family: monospace; font-size: 11px; color: #666; word-break: break-all; }
        input { padding: 8px; width: 60px; }
    </style>
</head>
<body>
    <h1>Cursor Pagination Demo</h1>
    <p>PostgreSQL cursor pagination using composite index (created_at, id)</p>

    <div>
        <form method="get" style="display:inline">
            <a href="/">First Page</a>
            Page size: <input type="number" name="limit" value="`+strconv.Itoa(limit)+`" min="1" max="50">
            <button type="submit">Go</button>
        </form>
    </div>

    <table>
        <thead><tr><th>ID</th><th>Name</th><th>Created At</th></tr></thead>
        <tbody>`)

		if len(resp.Users) == 0 {
			fmt.Fprint(w, `<tr><td colspan="3">No users. Run: curl -X POST http://localhost:8080/api/populate</td></tr>`)
		} else {
			for _, u := range resp.Users {
				fmt.Fprintf(w, `<tr><td>%s</td><td>%s</td><td>%s</td></tr>`,
					u.ID, u.Name, u.CreatedAt.Format("2006-01-02 15:04:05"))
			}
		}

		fmt.Fprint(w, `</tbody>
    </table>

    <div>`)

		if resp.HasNextPage {
			fmt.Fprintf(w, `<a href="/?limit=%d&after=%s">Next Page</a>`,
				limit, resp.EndCursor)
		}

		fmt.Fprintf(w, `<span>Showing %d users</span>
    </div>

    <div style="margin-top:20px">
        <small>Cursor: <span class="cursor">%s</span></small>
    </div>
</body>
</html>`, len(resp.Users), resp.EndCursor)
	})

	// Populate endpoint
	http.HandleFunc("/api/populate", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "POST only", 405)
			return
		}

		start := time.Now()
		db.Exec("TRUNCATE users")

		for i := 0; i < 10000; i++ {
			db.Exec(`INSERT INTO users (name, created_at) VALUES ($1, NOW() - (random() * interval '365 days'))`,
				fmt.Sprintf("User %d", rand.Intn(1000000)))
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"duration_seconds": time.Since(start).Seconds(),
		})
	})

	// Users endpoint
	http.HandleFunc("/api/users", func(w http.ResponseWriter, r *http.Request) {
		limit := 10
		if l, _ := strconv.Atoi(r.URL.Query().Get("limit")); l > 0 && l <= 50 {
			limit = l
		}

		resp, err := getUsers(db, r.URL.Query().Get("after"), limit)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	log.Println("Server: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
