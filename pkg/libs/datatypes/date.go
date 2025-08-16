package datatypes

import (
	"time"
)

type Date time.Time

func (d *Date) UnmarshalJSON(b []byte) error {
	parsed, err := time.Parse(`"`+time.DateOnly+`"`, string(b))
	if err != nil {
		return err
	}
	*d = Date(parsed)
	return nil
}

func (d Date) MarshalJSON() ([]byte, error) {
	return []byte(`"` + time.Time(d).Format(time.DateOnly) + `"`), nil
}
