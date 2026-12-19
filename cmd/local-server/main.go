package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/djablonski/wortblume/pkg/authn"
	"github.com/djablonski/wortblume/pkg/users"
)

func hello(w http.ResponseWriter, req *http.Request) {
	fmt.Fprintf(w, "[{ \"message\": \"hello\"},{ \"message\": \"world\"}]")
}

func login(w http.ResponseWriter, req *http.Request) {
	var userData users.User

	err := json.NewDecoder(req.Body).Decode(&userData)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	err = users.VerifyPassword(userData)
	if err != nil {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	tokenString, expirationTime, err := authn.CreateToken(userData.Username)
	http.SetCookie(w, &http.Cookie{
		Name:    "token",
		Value:   tokenString,
		Expires: *expirationTime,
	})

	w.WriteHeader(http.StatusOK)
}

func register(w http.ResponseWriter, req *http.Request) {

}

func main() {
	fs := http.FileServer(http.Dir("web"))
	http.Handle("/", fs)

	http.HandleFunc("/api/login", login)

	err := http.ListenAndServe(":8090", nil)
	if err != nil {
		log.Fatal(err)
	}
}
