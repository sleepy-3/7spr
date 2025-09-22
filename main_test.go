package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeWhenNotOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	cities := []string{"moscow", "tula"}

	for _, city := range cities {
		cafesCount := len(cafeList[city])

		requests := []struct {
			count int
			want  int
		}{
			{0, 0},
			{1, 1},
			{2, 2},
			{100, cafesCount},
		}
		for _, v := range requests {
			url := "/cafe?count=" + strconv.Itoa(v.count) + "&city=" + city
			response := httptest.NewRecorder()
			req := httptest.NewRequest("GET", url, nil)
			handler.ServeHTTP(response, req)
			assert.Equal(t, http.StatusOK, response.Code)

			cafeToStr := strings.TrimSpace(response.Body.String())
			if cafeToStr == "" {
				assert.Equal(t, v.want, 0)
			} else {
				cafes := strings.Split(cafeToStr, ",")
				assert.Equal(t, v.want, len(cafes))
			}
		}
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	city := "moscow"

	requests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}
	for _, v := range requests {
		url := ("/cafe?city=" + city + "&search=" + v.search)
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)
		handler.ServeHTTP(response, req)
		assert.Equal(t, http.StatusOK, response.Code)

		cafeToStr := strings.TrimSpace(response.Body.String())
		if cafeToStr == "" {
			assert.Equal(t, v.wantCount, 0)
			continue
		}
		cafes := strings.Split(cafeToStr, ",")
		assert.Equal(t, v.wantCount, len(cafes))

		for _, cafe := range cafes {
			strings.Contains(strings.ToLower(cafe), v.search)
		}
	}
}
