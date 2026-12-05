package actioninfo

import (
	"fmt"
	"log"
)

// DataParser описывает методы для обработки данных
// о тренировках и дневной активности.
type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

// Info обрабатывает набор данных об активности.
func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		// Разбираем входную строку.
		err := dp.Parse(data)
		if err != nil {
			log.Printf("Ошибка парсинга данных: %v", err)
			continue
		}

		// Формируем информацию об активности.
		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("Ошибка формирования информации: %v", err)
			continue
		}

		// Выводим результат.
		fmt.Println(info)
	}
}
