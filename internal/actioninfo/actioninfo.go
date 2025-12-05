package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(data string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		// Распарсить каждое значение
		err := dp.Parse(data)
		if err != nil {
			// Логируем ошибку парсинга и переходим к следующей итерации
			log.Printf("Ошибка парсинга данных '%s': %v\n", data, err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			// Логируем ошибку получения информации
			log.Printf("Ошибка получения информации об активности: %v\n", err)
			continue
		}
		// Выводим информацию
		fmt.Println(info)
	}
}
