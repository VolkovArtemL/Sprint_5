package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {

	if datastring == "" {
		return fmt.Errorf("пустая строка")
	}

	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return fmt.Errorf("неверный формат: ожидается 2 поля (шаги, длительность), получено %d", len(parts))
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("ошибка конвертации шагов '%s': %w", parts[0], err)
	}
	if steps <= 0 {
		return fmt.Errorf("количество шагов должно быть больше 0, получено %d", steps)
	}
	ds.Steps = steps

	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return fmt.Errorf("ошибка парсинга длительности '%s': %w", parts[1], err)
	}
	if duration <= 0 {
		return fmt.Errorf("продолжительность должна быть больше 0, получена %v", duration)
	}
	ds.Duration = duration

	return nil

}

func (ds DaySteps) ActionInfo() (string, error) {

	if ds.Steps <= 0 {
		return "", fmt.Errorf("количество шагов должно быть больше 0, получено %d", ds.Steps)
	}
	if ds.Duration <= 0 {
		return "", fmt.Errorf("продолжительность должна быть больше 0, получена %v", ds.Duration)
	}
	if ds.Personal.Weight <= 0 {
		return "", fmt.Errorf("вес должен быть положительным, получен %.2f", ds.Personal.Weight)
	}
	if ds.Personal.Height <= 0 {
		return "", fmt.Errorf("рост должен быть положительным, получен %.2f", ds.Personal.Height)
	}

	distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)

	spentCalories, err := spentenergy.WalkingSpentCalories(
		ds.Steps,
		ds.Personal.Weight,
		ds.Personal.Height,
		ds.Duration)
	if err != nil {
		return "", fmt.Errorf("ошибка подсчета потраченных калорий: %w", err)
	}

	result := fmt.Sprintf("Количество шагов: %d.\n", ds.Steps)
	result += fmt.Sprintf("Дистанция составила %.2f км.\n", distance)
	result += fmt.Sprintf("Вы сожгли %.2f ккал.\n", spentCalories)

	return result, nil
}
