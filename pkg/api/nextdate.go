package api

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	dstartsTime, err := time.Parse("20060102", dstart)
	// nowString := now.Format("20060102")
	if err != nil {
		return "", err
	}

	arrRepeat := strings.Fields(repeat)
	if len(arrRepeat) == 0 {
		return "", fmt.Errorf("wrong format")
	}
	if arrRepeat[0] == "d" && len(arrRepeat) == 2 {
		days, err := strconv.Atoi(arrRepeat[1])
		if err != nil {
			return "", err
		}
		if days > 400 || days < 1 {
			return "", fmt.Errorf("wrong parameter")
		}
		for {
			dstartsTime = dstartsTime.AddDate(0, 0, days)
			if afterNow(dstartsTime, now) {
				break
			}
		}
	} else if arrRepeat[0] == "y" && len(arrRepeat) == 1 {
		dstartsTime = dstartsTime.AddDate(1, 0, 0)
		for !afterNow(dstartsTime, now) {
			dstartsTime = dstartsTime.AddDate(1, 0, 0)
		}
	} else if arrRepeat[0] == "w" && len(arrRepeat) == 2 {
		needDay := strings.Split(arrRepeat[1], ",")
		var allowed [8]bool
		for _, x := range needDay {
			day, err := strconv.Atoi(strings.TrimSpace(x))
			if err != nil {
				return "", err
			}
			if day > 7 || day < 1 {
				return "", fmt.Errorf("wrong parameter")
			}
			allowed[day] = true
		}
		for !afterNow(dstartsTime, now) {
			dstartsTime = dstartsTime.AddDate(0, 0, 1)
		}
		var found bool
		for i := 0; i < 7; i++ {
			day := int(dstartsTime.Weekday())
			if day == 0 {
				day = 7
			}
			if allowed[day] {
				found = true
				break
			}
			dstartsTime = dstartsTime.AddDate(0, 0, 1)
		}
		if found == false {
			return "", fmt.Errorf("error")
		}

	} else if arrRepeat[0] == "m" && (len(arrRepeat) == 2 || len(arrRepeat) == 3) {
		if len(arrRepeat) == 2 {
			needDay := strings.Split(arrRepeat[1], ",")
			var allowed []int
			for _, x := range needDay {
				day, err := strconv.Atoi(strings.TrimSpace(x))
				if day == 0 || day > 31 || day <= -3 {
					return "", fmt.Errorf("wrong parameter")
				}
				if err != nil {
					return "", err
				}
				allowed = append(allowed, day)
			}

			for !afterNow(dstartsTime, now) {
				dstartsTime = dstartsTime.AddDate(0, 0, 1)
			}
			var found bool
			for i := 0; i < 400; i++ {
				needDays := fullDays(allowed, dstartsTime)
				_, _, day := dstartsTime.Date()
				if slices.Contains(needDays, day) {
					found = true
					break
				}
				dstartsTime = dstartsTime.AddDate(0, 0, 1)
			}
			if found == false {
				return "", fmt.Errorf("error")
			}
		} else {
			for !afterNow(dstartsTime, now) {
				dstartsTime = dstartsTime.AddDate(0, 0, 1)
			}
			needDay := strings.Split(arrRepeat[1], ",")
			var allowed []int
			for _, x := range needDay {
				day, err := strconv.Atoi(strings.TrimSpace(x))
				if day == 0 || day > 31 || day <= -3 {
					return "", fmt.Errorf("wrong parameter")
				}
				if err != nil {
					return "", err
				}
				allowed = append(allowed, day)
			}

			needMonth := strings.Split(arrRepeat[2], ",")
			var allowedMonth []int
			for _, x := range needMonth {
				month, err := strconv.Atoi(strings.TrimSpace(x))
				if month > 12 || month < 1 {
					return "", fmt.Errorf("wrong parameter")
				}
				if err != nil {
					return "", err
				}
				allowedMonth = append(allowedMonth, month)
			}
			flag := false
			for i := 0; i < 400; i++ {
				needDays := fullDays(allowed, dstartsTime)
				if slices.Contains(allowedMonth, int(dstartsTime.Month())) {
					if slices.Contains(needDays, int(dstartsTime.Day())) {
						flag = true
						break
					}
				}
				dstartsTime = dstartsTime.AddDate(0, 0, 1)
			}
			if flag == false {
				return "", fmt.Errorf("error")
			}

		}
	} else {
		return "", fmt.Errorf("wrong parameter")
	}
	return dstartsTime.Format("20060102"), nil

}

func fullDays(dataDays []int, nowMonth time.Time) []int {
	var newArr []int
	y, m, _ := nowMonth.Date()
	nextFirst := time.Date(y, m+1, 1, 0, 0, 0, 0, time.UTC)
	lastDay := nextFirst.AddDate(0, 0, -1)
	_, _, daysInMonth := lastDay.Date()
	for _, x := range dataDays {
		if x > 0 {
			if x <= daysInMonth {
				if !slices.Contains(newArr, x) {
					newArr = append(newArr, x)
				}
			}
		} else {
			if 1 <= daysInMonth+x+1 {
				if !slices.Contains(newArr, daysInMonth+x+1) {
					newArr = append(newArr, daysInMonth+x+1)
				}
			}
		}
	}
	return newArr
}

func afterNow(data, now time.Time) bool {
	y1, m1, d1 := data.Date()
	y2, m2, d2 := now.Date()
	newData := time.Date(y1, m1, d1, 0, 0, 0, 0, time.UTC)
	newNow := time.Date(y2, m2, d2, 0, 0, 0, 0, time.UTC)
	return newData.After(newNow)
}

func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")
	if repeat == "" || date == "" {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, "wrong parameter")
		return
	}
	nowStr := r.FormValue("now")
	var now time.Time
	var err error
	if nowStr == "" {
		t := time.Now()
		now = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	} else {
		now, err = time.Parse("20060102", nowStr)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, "wrong parameter")
			return
		}
	}
	var ans string
	ans, err = NextDate(now, date, repeat)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, err.Error())
		return
	}
	fmt.Fprint(w, ans)

}
