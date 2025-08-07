package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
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

func TestCafeCount(t *testing.T) {
	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, len(cafeList["moscow"])},
	}

	for _, tc := range requests {
		url := fmt.Sprintf("/cafe?city=moscow&count=%d", tc.count)
		handler := http.HandlerFunc(mainHandle)
		req := httptest.NewRequest(http.MethodGet, url, nil)
		w := httptest.NewRecorder()
		handler(w, req)

		res := w.Result()
		defer res.Body.Close()

		require.Equal(t, http.StatusOK, res.StatusCode)

		data, err := io.ReadAll(res.Body)
		require.NoError(t, err)

		if strings.TrimSpace(string(data)) == "" {
			assert.Equal(t, 0, tc.want)
			continue
		}

		cafes := strings.Split(string(data), ",")
		assert.Equal(t, tc.want, len(cafes), "count=%d", tc.count)
	}
}

func TestCafeSearch(t *testing.T) {
	requests := []struct {
		search    string
		wantCount int
	}{
		{"мороженное", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, tc := range requests {
		url := fmt.Sprintf("/cafe?city=moscow&search=%s", tc.search)
		handler := http.HandlerFunc(mainHandle)
		req := httptest.NewRequest(http.MethodGet, url, nil)
		w := httptest.NewRecorder()
		handler(w, req)

		res := w.Result()
		defer res.Body.Close()

		require.Equal(t, http.StatusOK, res.StatusCode)

		data, err := io.ReadAll(res.Body)
		require.NoError(t, err)

		if strings.TrimSpace(string(data)) == "" {
			assert.Equal(t, 0, tc.wantCount)
			continue
		}

		cafes := strings.Split(string(data), ",")
		assert.Equal(t, tc.wantCount, len(cafes), "search=%s", tc.search)

		for _, cafe := range cafes {
			assert.Contains(t,
				strings.ToLower(cafe),
				strings.ToLower(tc.search),
				"cafe %q doesn't contain %q",
				cafe, tc.search,
			)
		}
	}
}
