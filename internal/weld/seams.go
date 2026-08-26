package weld

import (
	"sort"

	"steelpickle/internal/domain"
	"steelpickle/internal/store"
)

func (w *Welder) SeamHistory(limit int) ([]domain.WeldRecord, error) {
	keys, err := w.store.List(store.SeamPrefix)
	if err != nil {
		return nil, err
	}
	records := make([]domain.WeldRecord, 0)
	for _, key := range keys {
		rec, ok, err := store.LoadJSON[domain.WeldRecord](w.store, key)
		if err != nil {
			return nil, err
		}
		if ok {
			records = append(records, rec)
		}
	}
	sort.Slice(records, func(i, j int) bool {
		return records[i].At.After(records[j].At)
	})
	if limit > 0 && len(records) > limit {
		records = records[:limit]
	}
	return records, nil
}
