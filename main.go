package main

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

// struct สำหรับเก็บข้อมูลแต่ละรายการ
type Todo struct {
	ID    int
	Title string
	Done  bool
}

// โหลด template ไว้ล่วงหน้า
var tmpl = template.Must(template.ParseFiles("template/index.html"))

// Handler สำหรับหน้าหลัก
func todoHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, title, done FROM todos")
	if err != nil {
		http.Error(w, "Failed to fetch todos", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var todos []Todo
	for rows.Next() {
		var t Todo
		if err := rows.Scan(&t.ID, &t.Title, &t.Done); err != nil {
			http.Error(w, "Failed to scan todo", http.StatusInternalServerError)
			return
		}
		todos = append(todos, t)
	}

	tmpl.Execute(w, todos)
}

// Handler สำหรับเพิ่มรายการ
func addTodoHandler(w http.ResponseWriter, r *http.Request) {
	title := r.FormValue("title")
	if title != "" {
		_, err := db.Exec("INSERT INTO todos (title, done) VALUES (?, ?)", title, false)
		if err != nil {
			http.Error(w, "Failed to add todo", http.StatusInternalServerError)
			return
		}
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func toggleTodoHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/toggle-todo/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	_, err = db.Exec("UPDATE todos SET done = NOT done WHERE id = ?", id)
	if err != nil {
		http.Error(w, "Failed to toggle todo", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Handler ลบรายการ
func deleteTodoHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/delete-todo/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	_, err = db.Exec("DELETE FROM todos WHERE id = ?", id)
	if err != nil {
		http.Error(w, "Failed to delete todo", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func initDB() {
	var err error
	db, err = sql.Open("sqlite3", "./todolist.db")
	if err != nil {
		log.Fatal(err)
	}

	createTableSQL := `CREATE TABLE IF NOT EXISTS todos(
	"id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
	"title" TEXT,
	"done" BOOLEAN
	);`

	statement, err := db.Prepare(createTableSQL)
	if err != nil {
		log.Fatal(err)
	}
	statement.Exec()
}

func main() {
	//กำหนด Route และ Handler
	initDB()
	defer db.Close()
	fs := http.FileServer(http.Dir("./static/"))
	http.HandleFunc("/", todoHandler)
	http.HandleFunc("/add-todo", addTodoHandler)
	http.HandleFunc("/toggle-todo/", toggleTodoHandler)
	http.HandleFunc("/delete-todo/", deleteTodoHandler)
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	log.Println("Sever starting port 8080...")

	//รันเซิร์ฟเวอร์ที่พอร์ต 8080
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("ListenAndServe:", err)
	}
}
