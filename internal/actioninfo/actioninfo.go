package actioninfo

import (
	"fmt"
	"log"
	"strings"
)

// DataParser описывает общий интерфейс для тренировок и дневной активности.
type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info выводит информацию обо всех активностях из набора данных.
func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		if err := dp.Parse(data); err != nil {
			log.Println(err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Println(err)
			continue
		}

		if !strings.HasSuffix(info, "\n") {
			info += "\n"
		}
		fmt.Print(info)
	}
}
