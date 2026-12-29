package misc

import (
	"fmt"
	"sync"
	"time"

	"golang.org/x/text/language"
)

//----------------------------------------------------------------------------------------------------------------------------//

// DateFormat -- standard format of the date
const DateFormat string = "02-01-2006"

// DateFormatRev -- reversed format of the date
const DateFormatRev string = "2006-01-02"

// TimeFormat -- format of the time
const TimeFormat string = "15:04:05"

// TimeFormatWithMS -- format of the time with milliseconds
const TimeFormatWithMS string = "15:04:05.000"

// TimeFormatWithUS -- format of the time with microseconds
const TimeFormatWithUS string = "15:04:05.000000"

// TimeFormatWithNS -- format of the time with namoseconds
const TimeFormatWithNS string = "15:04:05.000000000"

// DateTimeFormatTZ --
const DateTimeFormatTZ = "Z07:00"

// DateTimeFormat -- format of the date and time
const DateTimeFormat string = DateFormat + " " + TimeFormat

// DateTimeFormatRev -- standard format of the date and time with reversed date
const DateTimeFormatRev string = DateFormatRev + " " + TimeFormat

// DateTimeFormatWithMS -- standard format of the date and time with milliseconds
const DateTimeFormatWithMS string = DateFormat + " " + TimeFormatWithMS

// DateTimeFormatRevWithMS -- standard format of the date and time with reversed date and milliseconds
const DateTimeFormatRevWithMS string = DateFormatRev + " " + TimeFormatWithMS

// DateTimeFormatJSON -- JSON format
const DateTimeFormatJSONWithoutZ string = DateFormatRev + "T" + TimeFormatWithMS
const DateTimeFormatJSONWithoutZus string = DateFormatRev + "T" + TimeFormatWithUS
const DateTimeFormatJSONWithoutZns string = DateFormatRev + "T" + TimeFormatWithNS
const DateTimeFormatJSON string = DateTimeFormatJSONWithoutZ + "Z"
const DateTimeFormatJSONus string = DateTimeFormatJSONWithoutZus + "Z"
const DateTimeFormatJSONns string = DateTimeFormatJSONWithoutZns + "Z"

// DateTimeFormatJSONTZ -- JSON format with TZ
const DateTimeFormatJSONTZ string = DateTimeFormatJSONWithoutZ + DateTimeFormatTZ
const DateTimeFormatJSONTZus string = DateTimeFormatJSONWithoutZus + DateTimeFormatTZ
const DateTimeFormatJSONTZns string = DateTimeFormatJSONWithoutZns + DateTimeFormatTZ

// DateTimeFormatShortJSON -- Short JSON format
const DateTimeFormatShortJSON string = DateFormatRev + "T" + TimeFormat

// DateTimeFormatShortJSONTZ -- Short JSON format with TZ
const DateTimeFormatShortJSONTZ string = DateTimeFormatShortJSON + DateTimeFormatTZ

//----------------------------------------------------------------------------------------------------------------------------//

var jsonFormats = []string{
	DateTimeFormatJSON,
	DateTimeFormatJSONWithoutZ,
	DateTimeFormatJSONTZ,
	DateTimeFormatShortJSON,
	DateTimeFormatShortJSONTZ,
	DateFormatRev + "T" + TimeFormatWithMS + "-0700",
	DateFormatRev + "T" + TimeFormat + "-0700",
	DateFormatRev,
	DateFormatRev + "Z",
	DateFormatRev + "-0700",
}

// ParseJSONtime --
func ParseJSONtime(s string) (t time.Time, err error) {
	for _, f := range jsonFormats {
		t, err = time.Parse(f, s)
		if err == nil {
			return
		}
	}

	err = fmt.Errorf(`illegal time format`)
	return
}

//----------------------------------------------------------------------------------------------------------------------------//

// Time2JSON --
func Time2JSON(t time.Time) string {
	return t.UTC().Format(DateTimeFormatJSON)
}

// Time2JSONtz --
func Time2JSONtz(t time.Time) string {
	return t.Format(DateTimeFormatJSONTZ)
}

// UnixNano2JSON --
func UnixNano2JSON(ts int64) string {
	return Time2JSON(UnixNano2UTC(ts))
}

//----------------------------------------------------------------------------------------------------------------------------//

// UnixNano2UTC --
func UnixNano2UTC(ts int64) time.Time {
	return time.Unix(ts/int64(time.Second), ts%int64(time.Second)).UTC()
}

//----------------------------------------------------------------------------------------------------------------------------//

// NowUTC --
func NowUTC() time.Time {
	return time.Now().UTC()
}

// NowUnix --
func NowUnix() int64 {
	return time.Now().Unix()
}

// NowUnixNano --
func NowUnixNano() int64 {
	return time.Now().UnixNano()
}

//----------------------------------------------------------------------------------------------------------------------------//

type (
	localeCacheElm = struct {
		locale string
		lang   string
	}
)

var (
	localesMu    sync.RWMutex
	localesCache = make(map[string]localeCacheElm, 32)
)

func NormalizeLocale(src string) (locale string, lang string) {
	localesMu.RLock()
	c, exists := localesCache[src]
	localesMu.RUnlock()
	if exists {
		return c.locale, c.lang
	}

	defer func() {
		localesMu.Lock()
		localesCache[src] = localeCacheElm{
			locale: locale,
			lang:   lang,
		}
		localesMu.Unlock()
	}()

	l := language.Make(src)
	locale = l.String()
	if locale == "und" {
		locale = "en_US"
		lang = "en"
		return
	}

	b, _ := l.Base()
	lang = b.String()
	return
}

//----------------------------------------------------------------------------------------------------------------------------//
