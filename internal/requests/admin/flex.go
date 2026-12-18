package admin

import "encoding/json"

// FlexIDList 接受字符串/数字混合的 JSON 数组（null/空数组归一为空切片），忽略 0 值。
type FlexIDList []uint64

// UnmarshalJSON implements json.Unmarshaler.
func (l *FlexIDList) UnmarshalJSON(b []byte) error {
	var raw []json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	out := make([]uint64, 0, len(raw))
	for _, item := range raw {
		var f FlexID
		if err := f.UnmarshalJSON(item); err != nil {
			return err
		}
		if f != 0 {
			out = append(out, uint64(f))
		}
	}
	*l = out
	return nil
}
