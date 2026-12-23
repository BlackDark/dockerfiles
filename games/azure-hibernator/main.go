package main

import (
	"fmt"
	"net/http"
	"os/exec"
)

func runScript(script string) (string, error) {
	out, err := exec.Command("/bin/bash", "-c", script).Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func handleStart(w http.ResponseWriter, r *http.Request) {
	output, err := runScript("/scripts/start.sh")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Fprintf(w, "Start script output:\n%s", output)
}

func handleHibernate(w http.ResponseWriter, r *http.Request) {
	output, err := runScript("/scripts/hibernate.sh")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Fprintf(w, "Hibernate script output:\n%s", output)
}

func handleStatus(w http.ResponseWriter, r *http.Request) {
	output, err := runScript("/scripts/status.sh")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Fprintf(w, "Status script output:\n%s", output)
}

func main() {
	http.HandleFunc("/start", handleStart)
	http.HandleFunc("/hibernate", handleHibernate)
	http.HandleFunc("/status", handleStatus)

	fmt.Println("Server started at http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Error starting server: %s\n", err)
	}
}
