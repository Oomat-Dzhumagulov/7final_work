package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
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
	handler := http.HandlerFunc(mainHandle)

	city := "moscow"

	lenCafes := len(cafeList[city])

	testCases := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, lenCafes},
	}

	for _, tc := range testCases {
		t.Run("count="+strconv.Itoa(tc.count), func(t *testing.T) {
			url := "/cafe?city=" + city + "&count=" + strconv.Itoa(tc.count)

			res := httptest.NewRecorder()
			req := httptest.NewRequest("GET", url, nil)

			handler.ServeHTTP(res, req)

			assert.Equal(t, http.StatusOK, res.Code, "Статус код должен быть 200 OK")

			body := strings.TrimSpace(res.Body.String())

			if tc.want == 0 {
				assert.Empty(t, body, "тело должно быть пустым")
			} else {
				cafes := strings.Split(body, ",")

				assert.Equal(t, tc.want, len(cafes), "не соответсвует ожидаемому ответу. "+
					"Ожидали %d, Получили %d", tc.want, len(cafes))
			}
		})
	}

}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	testCases := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}
	for _, tc := range testCases {
		t.Run("search="+tc.search, func(t *testing.T) {
			url := "/cafe?city=moscow&search=" + url.QueryEscape(tc.search)

			res := httptest.NewRecorder()
			req := httptest.NewRequest("GET", url, nil)

			handler.ServeHTTP(res, req)

			assert.Equal(t, http.StatusOK, res.Code)

			body := strings.TrimSpace(res.Body.String())

			if tc.wantCount == 0 {
				assert.Empty(t, body)
			} else {
				cafes := strings.Split(body, ",")

				assert.Equal(t, tc.wantCount, len(cafes))

				for _, cafe := range cafes {
					cafeLower := strings.ToLower(cafe)
					searchLower := strings.ToLower(tc.search)

					assert.True(t, strings.Contains(cafeLower, searchLower),
						"%s должно содержать %s", cafe, tc.search)
				}
			}
		})
	}
}
