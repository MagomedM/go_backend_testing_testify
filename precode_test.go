package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMainHandlerWhenCountMoreThanTotal(t *testing.T) {
	totalCount := 4
	req := httptest.NewRequest("GET", "/cafe?city=moscow&count=10", nil) // здесь нужно создать запрос к сервису

	responseRecorder := httptest.NewRecorder()
	handler := http.HandlerFunc(mainHandle)
	handler.ServeHTTP(responseRecorder, req)

	// здесь нужно добавить необходимые проверки
	assert.Equal(t, http.StatusOK, responseRecorder.Code, "Неправильный код статуса")

	body := responseRecorder.Body.String()
	cafes := strings.Split(body, ",")
	assert.Len(t, cafes, totalCount, "Должны были вернутся все кафе, когда количество больше изначального")

	expectedCafes := cafeList["moscow"]
	for _, expectedCafe := range expectedCafes {
		assert.Contains(t, body, expectedCafe, "Должны были вернутся все кафе")
	}
}

func TestMainHandlerSuccess(t *testing.T) {
	req := httptest.NewRequest("GET", "/cafe?city=moscow&count=4", nil)

	responseRecorder := httptest.NewRecorder()
	handler := http.HandlerFunc(mainHandle)
	handler.ServeHTTP(responseRecorder, req)

	assert.Equal(t, http.StatusOK, responseRecorder.Code, "Неправильный код статуса")

	body := responseRecorder.Body.String()
	assert.NotEmpty(t, body, "Тело ответа пустое")

}

func TestMainHandlerWrongCity(t *testing.T) {
	req := httptest.NewRequest("GET", "/cafe?city=piter&count=4", nil)

	responseRecorder := httptest.NewRecorder()
	handler := http.HandlerFunc(mainHandle)
	handler.ServeHTTP(responseRecorder, req)

	assert.Equal(t, http.StatusBadRequest, responseRecorder.Code, "Неправильный код статуса")

	expected := "wrong city value"
	body := responseRecorder.Body.String()
	assert.Equal(t, expected, body, "Неправильный ответ")
}
