
package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func setup() {
	users = make(map[int]User)
	nextID = 1
}

func TestCreateUser(t *testing.T) {
	setup()

	req := httptest.NewRequest(
		http.MethodPost,
		"/users",
		strings.NewReader(
			`{"name":"Shubham","email":"shubham@gmail.com"}`,
		),
	)

	w := httptest.NewRecorder()
	userHandler(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected 201, got %d", w.Code)
	}
}

func TestGetUsers(t *testing.T) {
	setup()

	users[1] = User{1, "Shubham", "shubham@gmail.com"}

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	w := httptest.NewRecorder()

	userHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", w.Code)
	}
}

func TestGetUserByID(t *testing.T) {
	setup()

	users[1] = User{1, "Shubham", "shubham@gmail.com"}

	req := httptest.NewRequest(http.MethodGet, "/users/1", nil)
	w := httptest.NewRecorder()

	userHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", w.Code)
	}
}

func TestUpdateUser(t *testing.T) {
	setup()

	users[1] = User{1, "Shubham", "old@gmail.com"}

	req := httptest.NewRequest(
		http.MethodPut,
		"/users/1",
		strings.NewReader(
			`{"name":"Updated","email":"new@gmail.com"}`,
		),
	)

	w := httptest.NewRecorder()
	userHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", w.Code)
	}
}

func TestDeleteUser(t *testing.T) {
	setup()

	users[1] = User{1, "Shubham", "shubham@gmail.com"}

	req := httptest.NewRequest(http.MethodDelete, "/users/1", nil)
	w := httptest.NewRecorder()

	userHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", w.Code)
	}
}

func TestInvalidJSON(t *testing.T) {
	setup()

	req := httptest.NewRequest(
		http.MethodPost,
		"/users",
		strings.NewReader("invalid json"),
	)

	w := httptest.NewRecorder()
	userHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400, got %d", w.Code)
	}
}

func TestUserNotFound(t *testing.T) {
	setup()

	req := httptest.NewRequest(http.MethodGet, "/users/99", nil)
	w := httptest.NewRecorder()

	userHandler(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected 404, got %d", w.Code)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	setup()

	req := httptest.NewRequest(http.MethodPatch, "/users", nil)
	w := httptest.NewRecorder()

	userHandler(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected 405, got %d", w.Code)
	}
}
