package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

// Training содержит данные о тренировке.
type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

// Parse разбирает строку с данными о тренировке.
func (t *Training) Parse(datastring string) error {
	// Разделяем входную строку на отдельные значения.
	data := strings.Split(datastring, ",")

	// Проверяем количество элементов.
	if len(data) != 3 {
		return errors.New("неверный формат данных тренировки")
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
	duration, err := time.ParseDuration(data[2])
	if err != nil {
		return fmt.Errorf("ошибка при чтении продолжительности: %w", err)
	}

	if duration <= 0 {
		return errors.New("продолжительность должна быть больше нуля")
	}

	// Записываем полученные данные в структуру.
	t.Steps = steps
	t.TrainingType = data[1]
	t.Duration = duration

	return nil
}

// ActionInfo формирует информацию о тренировке.
func (t Training) ActionInfo() (string, error) {
	// Рассчитываем дистанцию.
	distance := spentenergy.Distance(t.Steps, t.Height)

	// Рассчитываем среднюю скорость.
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	// Рассчитываем потраченные калории.
	var calories float64
	var err error

	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(
			t.Steps,
			t.Weight,
			t.Height,
			t.Duration,
		)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(
			t.Steps,
			t.Weight,
			t.Height,
			t.Duration,
		)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	if err != nil {
		return "", err
	}

	// Формируем итоговую строку.
	result := fmt.Sprintf(
		"Тип тренировки: %s\n"+
			"Длительность: %.2f ч.\n"+
			"Дистанция: %.2f км.\n"+
			"Скорость: %.2f км/ч\n"+
			"Сожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		speed,
		calories,
	)

	return result, nil
}
