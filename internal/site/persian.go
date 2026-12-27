package site

import (
	"fmt"
	"strings"
	"time"
	_ "time/tzdata" // Tehran time without a host zoneinfo database
)

var persianDigits = strings.NewReplacer("0", "۰", "1", "۱", "2", "۲", "3", "۳", "4", "۴", "5", "۵", "6", "۶", "7", "۷", "8", "۸", "9", "۹")

// Digits writes ASCII digits as Persian digits.
func Digits(s string) string { return persianDigits.Replace(s) }

var jalaliMonths = [12]string{"فروردین", "اردیبهشت", "خرداد", "تیر", "مرداد", "شهریور", "مهر", "آبان", "آذر", "دی", "بهمن", "اسفند"}

// Jalali converts a Gregorian date to the Solar Hijri (Jalali) calendar.
func Jalali(gy, gm, gd int) (jy, jm, jd int) {
	daysBefore := [12]int{0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334}
	gy2 := gy
	if gm > 2 {
		gy2 = gy + 1
	}
	days := 355666 + 365*gy + (gy2+3)/4 - (gy2+99)/100 + (gy2+399)/400 + gd + daysBefore[gm-1]
	jy = -1595 + 33*(days/12053)
	days %= 12053
	jy += 4 * (days / 1461)
	days %= 1461
	if days > 365 {
		jy += (days - 1) / 365
		days = (days - 1) % 365
	}
	if days < 186 {
		jm = 1 + days/31
		jd = 1 + days%31
	} else {
		jm = 7 + (days-186)/30
		jd = 1 + (days-186)%30
	}
	return jy, jm, jd
}

// FormatTehran renders t in Tehran time, Jalali date with Persian digits:
// "۶ دی ۱۴۰۵، ساعت ۰۲:۳۹ به وقت تهران".
func FormatTehran(t time.Time) string {
	location, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		location = time.FixedZone("IRST", 3*3600+1800)
	}
	local := t.In(location)
	jy, jm, jd := Jalali(local.Year(), int(local.Month()), local.Day())
	return Digits(fmt.Sprintf("%d %s %d، ساعت %s", jd, jalaliMonths[jm-1], jy, local.Format("15:04"))) + " به وقت تهران"
}

var countryNames = map[string]string{
	"AE": "امارات", "AL": "آلبانی", "AR": "آرژانتین", "AZ": "آذربایجان", "BD": "بنگلادش", "BH": "بحرین", "BY": "بلاروس", "CL": "شیلی", "CO": "کلمبیا", "DZ": "الجزایر", "EG": "مصر", "HR": "کرواسی", "IQ": "عراق", "IS": "ایسلند", "JO": "اردن", "KE": "کنیا", "KH": "کامبوج", "KW": "کویت", "LK": "سری‌لانکا", "NE": "نیجر", "AF": "افغانستان", "MM": "میانمار", "LA": "لائوس", "BT": "بوتان", "MV": "مالدیو", "MN": "مغولستان", "KP": "کره شمالی", "SY": "سوریه", "YE": "یمن", "PS": "فلسطین", "LB": "لبنان", "MA": "مراکش", "ME": "مونته‌نگرو", "MK": "مقدونیه شمالی", "NG": "نیجریه", "NP": "نپال", "PE": "پرو", "PH": "فیلیپین", "PK": "پاکستان", "SI": "اسلوونی", "TJ": "تاجیکستان", "TM": "ترکمنستان", "TN": "تونس", "UZ": "ازبکستان", "AM": "ارمنستان", "AT": "اتریش", "AU": "استرالیا", "BE": "بلژیک", "BG": "بلغارستان",
	"BR": "برزیل", "CA": "کانادا", "CH": "سوئیس", "CN": "چین", "CY": "قبرس", "CZ": "چک", "DE": "آلمان",
	"DK": "دانمارک", "EE": "استونی", "ES": "اسپانیا", "FI": "فنلاند", "FR": "فرانسه", "GB": "انگلستان",
	"GE": "گرجستان", "GR": "یونان", "HK": "هنگ‌کنگ", "HU": "مجارستان", "ID": "اندونزی", "IE": "ایرلند",
	"IL": "اسرائیل", "IN": "هند", "IR": "ایران", "IT": "ایتالیا", "JP": "ژاپن", "KR": "کره جنوبی",
	"KZ": "قزاقستان", "LT": "لیتوانی", "LU": "لوکزامبورگ", "LV": "لتونی", "MD": "مولداوی", "MX": "مکزیک",
	"MY": "مالزی", "NL": "هلند", "NO": "نروژ", "NZ": "نیوزیلند", "OM": "عمان", "PL": "لهستان",
	"PT": "پرتغال", "QA": "قطر", "RO": "رومانی", "RS": "صربستان", "RU": "روسیه", "SA": "عربستان",
	"SE": "سوئد", "SG": "سنگاپور", "SK": "اسلواکی", "TH": "تایلند", "TR": "ترکیه", "TW": "تایوان",
	"UA": "اوکراین", "US": "آمریکا", "VN": "ویتنام", "ZA": "آفریقای جنوبی",
}

// CountryName is the Persian name of an ISO alpha-2 code, or the code.
func CountryName(code string) string {
	if name, ok := countryNames[strings.ToUpper(code)]; ok {
		return name
	}
	return strings.ToUpper(code)
}
