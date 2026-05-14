package domain

import "time"

// NormalizeMonth возвращает time.Time с днём, установленным на первое число месяца.
// Используется для гарантии того, что все даты, сохраняемые
// в базу данных, представляют начало месяца.
func NormalizeMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
}
