package discord

import (
	"encoding/json"
	"strconv"
	"time"
)

const discordEpochMs = 1420070400000

// ID is a Discord snowflake. It is transmitted as a string in JSON.
type ID string

func (id ID) String() string { return string(id) }
func (id ID) IsZero() bool   { return id == "" || id == "0" }

func (id ID) Uint64() (uint64, error) { return strconv.ParseUint(string(id), 10, 64) }
func (id ID) Int64() (int64, error) {
	u, err := id.Uint64()
	if err != nil {
		return 0, err
	}
	return int64(u), nil
}

// Time returns the creation time encoded in the snowflake.
func (id ID) Time() (time.Time, error) {
	u, err := id.Uint64()
	if err != nil {
		return time.Time{}, err
	}
	ms := int64(u>>22) + discordEpochMs
	return time.UnixMilli(ms).UTC(), nil
}

func ParseID(v uint64) ID { return ID(strconv.FormatUint(v, 10)) }

func (id ID) MarshalJSON() ([]byte, error) { return json.Marshal(string(id)) }

func (id *ID) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*id = ""
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		*id = ID(s)
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(b, &n); err != nil {
		return err
	}
	*id = ID(n.String())
	return nil
}
