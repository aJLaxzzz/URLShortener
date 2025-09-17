package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aJLaxzzz/URLShortener/internal/repository"
	"github.com/aJLaxzzz/URLShortener/internal/service"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
)

func TestNewHandler(t *testing.T) {
	store := repository.NewURLStore()
	svc := service.NewURLService(store)
	h := NewHandler(svc)

	assert.NotNil(t, h)
	assert.Equal(t, svc, h.service)
}

func TestHandler_ShortenURL_Success(t *testing.T) {
	store := repository.NewURLStore()
	svc := service.NewURLService(store)
	h := NewHandler(svc)

	payload := map[string]string{"original_url": "https://example.com"}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/shorten", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.ShortenURL(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var resBody map[string]string
	err := json.NewDecoder(resp.Body).Decode(&resBody)
	assert.NoError(t, err)
	assert.NotEmpty(t, resBody["shortened_url"])
}

func TestHandler_ShortenURL_InvalidJSON(t *testing.T) {
	store := repository.NewURLStore()
	svc := service.NewURLService(store)
	h := NewHandler(svc)

	req := httptest.NewRequest("POST", "/shorten", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.ShortenURL(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Contains(t, w.Body.String(), "Invalid JSON body")
}

func TestHandler_ShortenURL_EmptyURL(t *testing.T) {
	store := repository.NewURLStore()
	svc := service.NewURLService(store)
	h := NewHandler(svc)

	payload := map[string]string{"original_url": ""}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/shorten", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.ShortenURL(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Contains(t, w.Body.String(), "Original URL cannot be empty")
}

func TestHandler_ShortenURL_InvalidURL(t *testing.T) {
	store := repository.NewURLStore()
	svc := service.NewURLService(store)
	h := NewHandler(svc)

	payload := map[string]string{"original_url": "invalid-url"}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/shorten", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.ShortenURL(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Contains(t, w.Body.String(), "Invalid URL format")
}

func TestHandler_GetOriginalURL_Success(t *testing.T) {
	store := repository.NewURLStore()
	svc := service.NewURLService(store)
	h := NewHandler(svc)

	originalURL := "https://example.com"
	shortURL, _ := svc.SaveShortURL(originalURL)

	req := httptest.NewRequest("GET", "/"+shortURL, nil)
	w := httptest.NewRecorder()

	req = mux.SetURLVars(req, map[string]string{"shortened": shortURL})

	h.GetOriginalURL(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var resBody map[string]string
	err := json.NewDecoder(resp.Body).Decode(&resBody)
	assert.NoError(t, err)
	assert.Equal(t, originalURL, resBody["original_url"])
}

func TestHandler_GetOriginalURL_NotFound(t *testing.T) {
	store := repository.NewURLStore()
	svc := service.NewURLService(store)
	h := NewHandler(svc)

	req := httptest.NewRequest("GET", "/nonexistent", nil)
	w := httptest.NewRecorder()

	req = mux.SetURLVars(req, map[string]string{"shortened": "nonexistent"})

	h.GetOriginalURL(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assert.Contains(t, w.Body.String(), "Shortened URL not found")
}

func TestREST_Integration(t *testing.T) {
	store := repository.NewURLStore()
	svc := service.NewURLService(store)
	h := NewHandler(svc)

	payload := map[string]string{"original_url": "https://example.com"}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/shorten", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ShortenURL(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var resBody map[string]string
	err := json.NewDecoder(resp.Body).Decode(&resBody)
	assert.NoError(t, err)
	shortURL := resBody["shortened_url"]
	assert.NotEmpty(t, shortURL)

	reqGet := httptest.NewRequest("GET", "/"+shortURL, nil)
	wGet := httptest.NewRecorder()
	router := mux.NewRouter()
	router.HandleFunc("/{shortened}", h.GetOriginalURL)
	router.ServeHTTP(wGet, reqGet)

	respGet := wGet.Result()
	assert.Equal(t, http.StatusOK, respGet.StatusCode)

	var getRes map[string]string
	err = json.NewDecoder(respGet.Body).Decode(&getRes)
	assert.NoError(t, err)
	assert.Equal(t, "https://example.com", getRes["original_url"])
}

func TestHandler_ShortenURL_ServiceError(t *testing.T) {
	store := repository.NewURLStore()
	svc := service.NewURLService(store)
	handler := NewHandler(svc)

	req := httptest.NewRequest("POST", "/shorten", strings.NewReader(`{"url":"invalid-url"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.ShortenURL(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Original URL cannot be empty")
}

func TestHandler_GetOriginalURL_EmptyShortURL(t *testing.T) {
	store := repository.NewURLStore()
	svc := service.NewURLService(store)
	handler := NewHandler(svc)

	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	handler.GetOriginalURL(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Shortened URL cannot be empty")
}
