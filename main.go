package main

import (
	"flag"
	"log"
	"math/rand"
	"net/http"
	"path/filepath"
	"sync"
	"text/template"
	"time"
)

type frontEndHandler struct {
	once     sync.Once
	filename string
	template *template.Template
}

// handling the front end template
func (f *frontEndHandler) ServeHTTP(w http.ResponseWriter, req *http.Request) {

	f.once.Do(func() {
		f.template = template.Must(template.ParseFiles(filepath.Join("frontEnd", f.filename)))
	})

	f.template.Execute(w, req)
}

// Main function to start the web server
func main() {
	rand.Seed(time.Now().UnixNano())
	var addr = flag.String("addr", ":8080", "address of the app")
	flag.Parse()
	r := newRoom()

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.Handle("/", &frontEndHandler{filename: "index.html"})
	http.Handle("/chat", &frontEndHandler{filename: "chat.html"})
	http.HandleFunc("/room", func(w http.ResponseWriter, r *http.Request) {
		roomName := r.URL.Query().Get("room")
		if roomName == "" {
			http.Error(w, "Room name required!", http.StatusBadRequest)
			return
		}
		realRoom := getRoom(roomName)
		realRoom.ServeHTTP(w, r)
	})
	go r.run()

	// start the web server
	log.Println("Starting web server on:", *addr)
	if err := http.ListenAndServe(*addr, nil); err != nil {
		log.Fatal("Listen and serve:", err)
	}
}
