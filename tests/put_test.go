package tests

import (
	"fmt"
	"net/http"
	"queueservice/tests/suite"
	"testing"
)

func Test_Put(t *testing.T) {
	_, st := suite.New(t)

	const valuePets = 50

	endpoints := make([]string, valuePets)
	for i := 0; i < valuePets; i++ {
		rnd := st.Faker.IntRange(0, 100)

		if rnd > 20 {
			endpoints[i] = fmt.Sprintf("%s/pet?v=%s", st.BaseURL, st.Faker.PetName())
		} else {
			endpoints[i] = fmt.Sprintf("%s/pet?v=", st.BaseURL)
		}

		t.Logf("Сгенерировали эндпоинт: %s\n", endpoints[i])
	}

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

		// defer resp.Body.Close()

		// b, err := io.ReadAll(resp.Body)
		// if err != nil {
		// 	t.Fatalf("Ошибка при чтении ответа: %v", err)
		// 	continue
		// }
		// t.Logf("Ответ: %s\n", b)
	}
}
