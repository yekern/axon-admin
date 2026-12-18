package dict

import (
	"testing"

	"axon-admin/internal/models"
)

func TestNormalizeDictInputs(t *testing.T) {
	got, aerr := normalizeTypeInput(TypeInput{
		TypeKey:  " gender ",
		Name:     " 性别 ",
		NameI18n: map[string]string{"en": " Gender ", "ko": " "},
	})
	if aerr != nil {
		t.Fatalf("valid type rejected: %+v", aerr)
	}
	if got.TypeKey != "gender" || got.Name != "性别" || got.Status != models.AdminStatusEnabled || len(got.NameI18n) != 1 || got.NameI18n["en"] != "Gender" {
		t.Fatalf("type normalize mismatch: %+v", got)
	}
	if _, err := normalizeTypeInput(TypeInput{TypeKey: "Bad-Key", Name: "x"}); err == nil {
		t.Fatal("invalid type key should fail")
	}
	item, aerr := normalizeItemInput(ItemInput{DictType: "gender", Label: " 男 ", ItemValue: " male ", Sort: 1})
	if aerr != nil {
		t.Fatalf("valid item rejected: %+v", aerr)
	}
	if item.Label != "男" || item.ItemValue != "male" || item.Status != models.AdminStatusEnabled {
		t.Fatalf("item normalize mismatch: %+v", item)
	}
	if _, err := normalizeItemInput(ItemInput{DictType: "gender", Label: "男", ItemValue: "male", Sort: 100000}); err == nil {
		t.Fatal("out-of-range sort should fail")
	}
}
