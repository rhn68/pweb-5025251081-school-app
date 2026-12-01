package main

import (
	"net/http"
	"os"

	"github.com/gorilla/sessions"
)

var store *sessions.CookieStore

func InitSessionStore() {
	store = sessions.NewCookieStore(
		[]byte(os.Getenv("SESSION_KEY")),
	)

	store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   3600,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	}
}

func CreateSession(w http.ResponseWriter, r *http.Request, username, role string) error {

	session, err := store.New(r, "school-session")
	if err != nil {
		return err
	}

	session.Values["username"] = username
	session.Values["role"] = role

	session.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   3600,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	}

	return session.Save(r, w)
}

func GetRole(r *http.Request) (string, error) {
	session, err := store.Get(r, "school-session")
	if err != nil {
		return "", err
	}

	role, ok := session.Values["role"].(string)
	if !ok {
		return "", nil
	}

	return role, nil
}

func GetSession(r *http.Request) (string, error) {
	session, err := store.Get(r, "school-session")
	if err != nil {
		return "", err
	}

	username, ok := session.Values["username"].(string)
	if !ok {
		return "", nil
	}

	return username, nil
}

func DeleteSession(w http.ResponseWriter, r *http.Request) error {
	session, err := store.Get(r, "school-session")
	if err != nil {
		return err
	}

	session.Options.MaxAge = -1
	return session.Save(r, w)
}
