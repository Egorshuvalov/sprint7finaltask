package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		count int
		want  int
		city  string
	}{
		{0, 0, "moscow"},
		{1, 1, "tula"},
		{2, 2, "tula"},
		//{3, 3, "omsk"},
		{100, 0, "moscow"},
	}
	for _, v := range requests {

		if _, exists := cafeList[v.city]; !exists {
			t.Fatalf("Город %s не найден", v.city)
		}

		//minCount := min(count, len(cafeList[city]))
		url := fmt.Sprintf("/cafe?city=%s&count=%d", v.city, v.count)
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)
		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)
		body := strings.TrimSpace(response.Body.String())
		if v.count == 0 {
			assert.Empty(t, body)
			continue
		}
		cafes := strings.Split(body, ",")
		minCount := min(v.count, len(cafeList[v.city]))
		assert.Len(t, cafes, minCount)
		fmt.Println(response.Body.String(), response.Code)

		//assert.Equal(t, v.count, v.want)
	}
}

func TestNegative(t *testing.T) {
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
		fmt.Println(response.Body.String(), response.Code)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	requests := []struct {
		city      string
		search    string
		wantCount int
	}{
		{"moscow", "фасоль", 0},
		{"moscow", "кофе", 2},
		{"moscow", "вилка", 1},
	}
	for _, v := range requests {

		if _, exists := cafeList[v.city]; !exists {
			t.Fatalf("Город %s не найден", v.city)
		}

		url := fmt.Sprintf("/cafe?city=%s&search=%s", v.city, v.search)
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)
		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		body := strings.TrimSpace(response.Body.String())

		if body == "" {
			assert.Equal(t, 0, v.wantCount)
			continue
		}
		cafes := strings.Split(body, ",")
		assert.Len(t, cafes, v.wantCount)

		for _, cafeName := range cafes {
			searchLow := strings.ToLower(v.search)
			cafeNameLow := strings.ToLower(strings.TrimSpace(cafeName))
			assert.Contains(t, cafeNameLow, searchLow)
		}

		fmt.Println(response.Body.String(), response.Code)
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
		fmt.Println(response.Body.String(), response.Code)
	}
}
