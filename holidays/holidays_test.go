package holidays

import (
	"fmt"
	"testing"
	"time"
)

// TestIsHoliday
func TestIsHoliday(t *testing.T) {
	d := time.Date(2019, 10, 1, 0, 0, 0, 0, location)
	result, err := IsHoliday(d)
	if err != nil {
		t.Error(err)
	}

	if !result {
		t.Fail()
	}
}

// TestIsWorkingday
func TestIsWorkingday(t *testing.T) {
	d := time.Date(2019, 9, 30, 0, 0, 0, 0, location)
	result, err := IsWorkingDay(d)
	if err != nil {
		t.Error(err)
	}

	if !result {
		t.Fail()
	}
}

// TestGetNthWorkingDay
func TestGetNthWorkingDay(t *testing.T) {
	d := time.Date(2022, 10, 9, 5, 0, 0, 0, location)
	t.Run("TestGetNthWorkingDay", func(t *testing.T) {
		result, err := GetTNthWorkingDay(d, 3)
		if err != nil {
			t.Error(err)
		}
		fmt.Println(result)
	})
}

// GetSNthWorkingDay
func TestGetSNthWorkingDay(t *testing.T) {
	d := "2022-01-31 12:12:12"
	t.Run("GetSNthWorkingDay", func(t *testing.T) {
		result, err := GetSNthWorkingDay(d, 3)
		if err != nil {
			t.Error(err)
		}
		fmt.Println(result)
	})
}

// Test2027 核对 2027 年的放假日和调休上班日
func Test2027(t *testing.T) {
	cases := []struct {
		date    string
		holiday bool
		name    string
	}{
		{"2027-01-01", true, "元旦"},
		{"2027-01-03", true, "元旦"},
		{"2027-01-31", false, ""}, // 周日，春节调休上班
		{"2027-02-04", false, ""},
		{"2027-02-05", true, "春节"},
		{"2027-02-13", true, "春节"},
		{"2027-02-14", false, ""}, // 周日，春节调休上班
		{"2027-04-05", true, "清明节"},
		{"2027-04-06", false, ""},
		{"2027-05-01", true, "劳动节"},
		{"2027-05-05", true, "劳动节"},
		{"2027-05-08", false, ""}, // 周六，劳动节调休上班
		{"2027-06-09", true, "端午节"},
		{"2027-06-10", false, ""},
		{"2027-09-15", true, "中秋节"},
		{"2027-09-26", false, ""}, // 周日，国庆节调休上班
		{"2027-10-01", true, "国庆节"},
		{"2027-10-07", true, "国庆节"},
		{"2027-10-08", false, ""},
		{"2027-10-09", false, ""}, // 周六，国庆节调休上班
		{"2027-10-10", true, ""},  // 普通周日
	}

	for _, c := range cases {
		d, err := time.ParseInLocation("2006-01-02", c.date, location)
		if err != nil {
			t.Fatal(err)
		}

		holiday, err := IsHoliday(d)
		if err != nil {
			t.Fatal(err)
		}
		if holiday != c.holiday {
			t.Errorf("%s IsHoliday = %v, want %v", c.date, holiday, c.holiday)
		}

		workingday, err := IsWorkingDay(d)
		if err != nil {
			t.Fatal(err)
		}
		if workingday == c.holiday {
			t.Errorf("%s IsWorkingDay = %v, want %v", c.date, workingday, !c.holiday)
		}

		_, name, err := IsHolidayAndGetTraditionName(d)
		if err != nil {
			t.Fatal(err)
		}
		if name != c.name {
			t.Errorf("%s name = %q, want %q", c.date, name, c.name)
		}
	}
}
