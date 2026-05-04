package main

import (
	"fmt"
	"net/http"
	"time"
)

// animación simple
var frames = []string{
	"(•_•)",
	"( •_•)>⌐■-■",
	"(⌐■_■)",
}

// handler 
func streamHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming no soportado", http.StatusInternalServerError)
		return
	}

	for {
		for _, frame := range frames {
			fmt.Fprintf(w, "\r%s", frame)
			flusher.Flush()
			time.Sleep(400 * time.Millisecond)
		}
	}
}

// endpoint simple
func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hola desde Go 🚀")
}

func matrixHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming no soportado", http.StatusInternalServerError)
		return
	}

	chars := []rune("01")

	for i := 0; i < 100; i++ {
		line := ""
		for j := 0; j < 50; j++ {
			line += string(chars[(i+j)%len(chars)])
		}

		fmt.Fprintf(w, "%s\n", line)
		flusher.Flush()
		time.Sleep(50 * time.Millisecond)
	}
}

func main() {
	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/stream", streamHandler)
        http.HandleFunc("/matrix", matrixHandler)

	fmt.Println("Servidor corriendo en http://localhost:8680")
	http.ListenAndServe(":8680", nil)
}
