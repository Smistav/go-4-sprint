package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

// parseTraining парсит строку с данными об активности.
// Принимает формат "количество шагов,вид активности,продолжительность", например "3456,Ходьба,3h00m".
// Возвращает количество шагов, вид активности, продолжительность активности и ошибку.
// Если формат некорректен, возвращает нулевые значения и описание ошибки.
func parseTraining(data string) (int, string, time.Duration, error) {
	sliceParse := strings.Split(data, ",")
	if len(sliceParse) != 3 {
		return 0, "", 0, fmt.Errorf("некорректный формат входных данных")
	}
	steps, err := strconv.Atoi(sliceParse[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("некорректный формат количества шагов")
	}
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("количество шагов меньше или равно 0")
	}
	activityType := sliceParse[1]
	if activityType == "" {
		return 0, "", 0, fmt.Errorf("вид активности не указан")
	}
	activityDuration, err := time.ParseDuration(sliceParse[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("некорректный формат продолжительности активности")
	}
	if activityDuration <= 0 {
		return 0, "", 0, fmt.Errorf("продолжительность активности меньше или равна 0")
	}
	return steps, activityType, activityDuration, nil
}

// distance вычисляет пройденную дистанцию.
// Принимает количество шагов, рост пользователя в метрах.
// Возвращает дистанцию в километрах.
func distance(steps int, height float64) float64 {
	stepLength := float64(height) * stepLengthCoefficient
	return float64(steps) * stepLength / float64(mInKm)
}

// meanSpeed вычисляет среднюю скорость.
// Принимает количество шагов, рост пользователя в метрах, продолжительность активности.
// Возвращает среднюю скорость в километрах/час.
func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	return distance(steps, height) / duration.Hours()
}

// RunningSpentCalories рассчитывает количество потраченных каллорий при беге.
// Принимает данные количество, вес пользователя в кг, рост в м, длительностью активности.
// Возвращает количество сожженных калорий и ошибку, если она возникает.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if weight <= 0 {
		return 0, fmt.Errorf("некорректный вес")
	}
	if height <= 0 {
		return 0, fmt.Errorf("некорректный рост")
	}
	if steps <= 0 {
		return 0, fmt.Errorf("некорректное количество шагов")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("некорректная длительность")
	}
	return (weight * meanSpeed(steps, height, duration) * duration.Minutes()) / float64(minInH), nil
}

// WalkingSpentCalories рассчитывает количество потраченных каллорий при ходьбе.
// Принимает данные количество, вес пользователя в кг, рост в м, длительностью активности.
// Возвращает количество сожженных калорий и ошибку, если она возникает.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if weight <= 0 {
		return 0, fmt.Errorf("некорректный вес")
	}
	if height <= 0 {
		return 0, fmt.Errorf("некорректный рост")
	}
	if steps <= 0 {
		return 0, fmt.Errorf("некорректное количество шагов")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("некорректная длительность")
	}
	return (weight * meanSpeed(steps, height, duration) * duration.Minutes()) / float64(minInH) * walkingCaloriesCoefficient, nil
}

// TrainingInfo рассчитывает и возвращает строку с информацией о тренировке.
// Принимает данные в формате "количество шагов,вид активности,продолжительность",
// вес пользователя в кг и рост в м.
// Возвращает отформатированную строку с типом тренировки, длительностью, дистанцией,
// скоростью, количеством сожженных калорий и ошибкой, если она возникает.
func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activityType, activityDuration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	runningSpentCalories, err := RunningSpentCalories(steps, weight, height, activityDuration)
	if err != nil {
		fmt.Println(err)
		return "", err
	}
	walkingSpentCalories, err := WalkingSpentCalories(steps, weight, height, activityDuration)
	if err != nil {
		fmt.Println(err)
		return "", err
	}
	switch activityType {
	case "Ходьба":
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			activityType, activityDuration.Hours(), distance(steps, height), meanSpeed(steps, height, activityDuration), walkingSpentCalories), nil
	case "Бег":
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			activityType, activityDuration.Hours(), distance(steps, height), meanSpeed(steps, height, activityDuration), runningSpentCalories), nil
	}
	return "", fmt.Errorf("неизвестный тип тренировки")
}
