package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

// parsePackage парсит строку с данными о прогулке.
// Принимает формат "количество шагов,продолжительность", например "678,0h50m".
// Возвращает количество шагов, продолжительность прогулки и ошибку.
// Если формат некорректен, возвращает нулевые значения и описание ошибки.
func parsePackage(data string) (int, time.Duration, error) {
	sliceParse := strings.Split(data, ",")
	if len(sliceParse) != 2 {
		return 0, 0, fmt.Errorf("некорректный формат входных данных")
	}
	steps, err := strconv.Atoi(sliceParse[0])
	if err != nil {
		return 0, 0, fmt.Errorf("некорректный формат количества шагов")
	}
	if steps <= 0 {
		return 0, 0, fmt.Errorf("количество шагов меньше или равно 0")
	}
	walkDuration, err := time.ParseDuration(sliceParse[1])
	if err != nil {
		return 0, 0, fmt.Errorf("некорректный формат продолжительности прогулки")
	}
	if walkDuration <= 0 {
		return 0, 0, fmt.Errorf("продолжительность прогулки меньше или равна 0")
	}
	return steps, walkDuration, nil
}

// DayActionInfo рассчитывает и возвращает строку с информацией о дневной активности.
// Принимает данные о прогулке в формате "количество шагов,продолжительность",
// вес пользователя в кг и рост в м.
// Возвращает отформатированную строку с количеством шагов, пройденной дистанцией
// и количеством сожженных калорий.
// Если входные данные некорректны или пусты, функция выводит ошибку в консоль
// и возвращает пустую строку.
func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if steps <= 0 {
		log.Println(err)
		return ""
	}
	distance := float64(steps) * stepLength / float64(mInKm)
	walkingSpentCalories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Println(err)
		return ""
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps,
		distance,
		walkingSpentCalories,
	)
}
