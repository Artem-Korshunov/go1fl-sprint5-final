package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

// DaySteps содержит данные о дневной активности.
type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

// Parse разбирает строку с данными о прогулке.
func (ds *DaySteps) Parse(datastring string) error {
	// Разделяем строку на количество шагов и продолжительность.
	data := strings.Split(datastring, ",")

	// Проверяем количество элементов.
	if len(data) != 2 {
		return errors.New("неверный формат данных прогулки")
	}

	// Преобразуем количество шагов в int.
	steps, err := strconv.Atoi(data[0])
	if err != nil {
		return fmt.Errorf("ошибка при чтении количества шагов: %w", err)
	}

	if steps <= 0 {
		return errors.New("количество шагов должно быть больше нуля")
	}

	// Преобразуем продолжительность в time.Duration.
	duration, err := time.ParseDuration(data[1])
	if err != nil {
		return fmt.Errorf("ошибка при чтении продолжительности: %w", err)
	}

	if duration <= 0 {
		return errors.New("продолжительность должна быть больше нуля")
	}

	// Записываем полученные данные в структуру.
	ds.Steps = steps
	ds.Duration = duration

	return nil
}

// ActionInfo формирует информацию о дневной активности.
func (ds DaySteps) ActionInfo() (string, error) {
	// Рассчитываем дистанцию.
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	// Рассчитываем количество потраченных калорий.
	calories, err := spentenergy.WalkingSpentCalories(
		ds.Steps,
		ds.Weight,
		ds.Height,
		ds.Duration,
	)
	if err != nil {
		return "", err
	}

	// Формируем итоговую строку.
	result := fmt.Sprintf(
		"Количество шагов: %d.\n"+
			"Дистанция составила %.2f км.\n"+
			"Вы сожгли %.2f ккал.\n",
		ds.Steps,
		distance,
		calories,
	)

	return result, nil
}
