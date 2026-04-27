package tests

import (
	"fmt"
	"io"
	"net/http"
	"queueservice/tests/suite"
	"testing"
)

func Test_Get(t *testing.T) {
	_, st := suite.New(t)

	const valuePets = 50

	pets := make([]string, valuePets)
	for i := 0; i < valuePets; i++ {
		pets[i] = st.Faker.Animal()
	}
	endpoints := make([]string, valuePets)
	for i := 0; i < valuePets; i++ {
		endpoints[i] = fmt.Sprintf("%s/pet?v=%s", st.BaseURL, pets[i])

		t.Logf("Сгенерировали эндпоинт: %s\n", endpoints[i])
	}

	t.Log("\n\n\n\nДобавляем в очередь\n\n\n\n")
	// Добавляем в очередь
	for _, endpoint := range endpoints {
		t.Logf("Отправляем put-запрос на эндпоинт: %s\n", endpoint)
		req, err := http.NewRequest(http.MethodPut, endpoint, nil)
		if err != nil {
			t.Errorf("Ошибка при создании put-запроса: %v", err)
			continue
		}

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Errorf("Ошибка при выполнении put-запроса: %v", err)
			continue
		}

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Неверный статус код: %d", resp.StatusCode)
			continue
		}

		t.Logf("Успешно добавили в очередь")
	}

	t.Log("\n\n\n\nИзвлекаем из очереди половину\n\n\n\n")
	// Получаем из очереди половину
	endpoint := fmt.Sprintf("%s/pet", st.BaseURL)
	for i := 0; i < valuePets/2; i++ {
		t.Logf("Текущая позиция в массиве: %d\n", i)
		t.Logf("GET-запрос к эндпоинту: %s\n", endpoint)
		resp, err := http.Get(endpoint)
		if err != nil {
			t.Errorf("Ошибка при GET-запросе: %v\n", err)
			continue
		}

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Неверный статус код: %d", resp.StatusCode)
			continue
		}

		defer resp.Body.Close()

		b, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Errorf("Ошибка при чтении ответа: %v\n", err)
			continue
		}

		if string(b) != pets[i] {
			t.Errorf("Неверный ответ: %s, ожидалось: %s\n", b, pets[i])
			continue
		}

		t.Logf("Ответ: %s\n", b)
	}

	t.Log("\n\n\n\nИзвлекаем из очереди остальную половину с ожиданием\n\n\n\n")
	for i := valuePets / 2; i < valuePets; i++ {
		t.Logf("Текущая позиция в массиве: %d\n", i)
		duration := st.Faker.IntRange(1, 10)
		endpointWait := fmt.Sprintf("%s/pet?timeout=%d", st.BaseURL, duration)
		t.Logf("GET-запрос к эндпоинту: %s\n", endpointWait)
		resp, err := http.Get(endpointWait)
		if err != nil {
			t.Errorf("Ошибка при GET-запросе: %v\n", err)
			continue
		}

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Неверный статус код: %d", resp.StatusCode)
			continue
		}

		defer resp.Body.Close()

		b, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Errorf("Ошибка при чтении ответа: %v\n", err)
			continue
		}

		if string(b) != pets[i] {
			t.Errorf("Неверный ответ: %s, ожидалось: %s\n", b, pets[i])
			continue
		}

		t.Logf("Ответ: %s\n", b)
	}
}
