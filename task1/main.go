package main

import "fmt"

const MinYear, MaxYear = 1900, 2100

func IsLeap(y int) bool {
	return y%400 == 0 || y%4 == 0 && y%100 != 0
}

func DaysInMonth(y, m int) (int, error) {
	if y < MinYear || y > MaxYear {
		return 0, fmt.Errorf("year %d out of range 1900-2100", y)
	}
	switch m {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31, nil
	case 4, 6, 9, 11:
		return 30, nil
	case 2:
		if IsLeap(y) {
			return 29, nil
		}
		return 28, nil
	}
	return 0, fmt.Errorf("invalid month %d", m)
}

func validate(y, m, d int) error {
	days, err := DaysInMonth(y, m)
	if y < MinYear || y > MaxYear {
		return err
	}
	if err != nil || d < 1 || d > days {
		return fmt.Errorf("invalid date %04d-%02d-%02d", y, m, d)
	}
	return nil
}

func DayOfYear(y, m, d int) (int, error) {
	if err := validate(y, m, d); err != nil {
		return 0, err
	}
	for i := 1; i < m; i++ {
		days, _ := DaysInMonth(y, i)
		d += days
	}
	return d, nil
}

func AddDays(y, m, d, n int) (int, int, int, error) {
	if err := validate(y, m, d); err != nil {
		return 0, 0, 0, err
	}
	if n < 0 {
		return 0, 0, 0, fmt.Errorf("n must not be negative")
	}
	for i := 0; i < n; i++ {
		days, _ := DaysInMonth(y, m)
		d++
		if d > days {
			d = 1
			m++
		}
		if m > 12 {
			m = 1
			y++
		}
		if y > MaxYear {
			return 0, 0, 0, fmt.Errorf("year %d out of range 1900-2100", y)
		}
	}
	return y, m, d, nil
}

func Weekday(y, m, d int) (string, error) {
	days, err := DayOfYear(y, m, d)
	if err != nil {
		return "", err
	}
	for i := MinYear; i < y; i++ {
		days += 365
		if IsLeap(i) {
			days++
		}
	}
	names := []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}
	return names[(days-1)%7], nil
}

func printDay(y, m, d int) {
	v, err := DayOfYear(y, m, d)
	fmt.Printf("DayOfYear(%04d-%02d-%02d)", y, m, d)
	if err != nil {
		fmt.Println(":", err)
	} else {
		fmt.Printf(" = %d\n", v)
	}
}

func printAdd(y, m, d, n int) {
	a, b, c, err := AddDays(y, m, d, n)
	fmt.Printf("AddDays(%04d-%02d-%02d, %d)", y, m, d, n)
	if err != nil {
		fmt.Println(":", err)
	} else {
		fmt.Printf(" = %04d-%02d-%02d\n", a, b, c)
	}
}

func printWeek(y, m, d int) {
	v, err := Weekday(y, m, d)
	fmt.Printf("Weekday(%04d-%02d-%02d)", y, m, d)
	if err != nil {
		fmt.Println(":", err)
	} else {
		fmt.Printf(" = %s\n", v)
	}
}

func main() {
	printDay(2026, 9, 1)
	printDay(2024, 12, 31)
	printDay(2026, 2, 29)

	printAdd(2026, 12, 25, 10)
	printAdd(2024, 2, 28, 1)
	printAdd(2026, 1, 31, 365)
	printAdd(2026, 1, 1, -1)

	printWeek(2000, 1, 1)
	printWeek(2026, 9, 1)
	printWeek(2026, 12, 13)
	printWeek(1899, 12, 31)
}
