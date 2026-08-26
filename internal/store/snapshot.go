package store

import (
	"encoding/json"
	"os"
)

func SaveJSON[T any](s *FileStore, key string, value T) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return s.Save(key, data)
}

func LoadJSON[T any](s *FileStore, key string) (T, bool, error) {
	var out T
	data, err := s.Load(key)
	if err != nil {
		if os.IsNotExist(err) {
			return out, false, nil
		}
		return out, false, err
	}
	if len(data) == 0 {
		return out, false, nil
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return out, false, err
	}
	return out, true, nil
}

func LoadFloat(s *FileStore, key string) (float64, error) {
	data, err := s.Load(key)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	if len(data) == 0 {
		return 0, nil
	}
	var value float64
	if err := json.Unmarshal(data, &value); err != nil {
		return 0, err
	}
	return value, nil
}
