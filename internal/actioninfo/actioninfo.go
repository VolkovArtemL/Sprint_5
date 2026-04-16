package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for i, data := range dataset {
		err := dp.Parse(data)
		if err != nil {

			log.Printf("Ошибка парсинга строки %d: %s - %v\n", i, data, err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {

			log.Printf("Ошибка получения информации для строки %d: %s - %v\n", i, data, err)
			continue
		}

		fmt.Println(info)
	}
}
