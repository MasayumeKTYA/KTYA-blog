package model

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"
	"time"
)

type LocalTime time.Time

func (t *LocalTime) MarshalJSON() ([]byte, error) {
	tTime := time.Time(*t)
	return []byte(fmt.Sprintf("\"%v\"", tTime.Format("2006-01-02 15:04:05"))), nil
}

func (t *LocalTime) UnmarshalJSON(data []byte) error {
	timeStr := strings.Trim(string(data), "\"")
	t1, err := time.ParseInLocation("2006-01-02 15:04:05", timeStr, time.Local)

	*t = LocalTime(t1)
	if err != nil {
		return errors.New("时间格式有误，转换失败")
	}
	return nil

}

func (t LocalTime) Value() (driver.Value, error) {
	var zeroTime time.Time
	tlt := time.Time(t)
	if tlt.UnixMicro() == zeroTime.UnixMicro() {
		return nil, nil
	}
	return tlt, nil
}

func (t *LocalTime) Scan(v any) error {
	if value, ok := v.(time.Time); ok {
		*t = LocalTime(value)
		return nil
	}
	return fmt.Errorf("不能转换 %V 为时间戳", v)
}
