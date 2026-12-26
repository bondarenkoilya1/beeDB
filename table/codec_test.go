package table

import (
	"bytes"
	"reflect"
	"testing"
)

func TestCatalogTags(t *testing.T) {
	schema := Table{Name: "users", Cols: []Column{{Name: "id", DataType: TypeInteger}, {Name: "name", DataType: TypeText}}}
	got, err := EncodeSchema(schema)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "[table:users;cells:{id:0}{name:1}]" {
		t.Fatalf("unexpected schema %q", got)
	}
	old := append([]byte(legacyTag), []byte("users;cells:{id:0}{name:1}]")...)
	for _, data := range [][]byte{old, got} {
		before := bytes.Clone(data)
		decoded, err := DecodeSchema(data)
		if err != nil || !reflect.DeepEqual(decoded, schema) {
			t.Fatalf("decoded %+v: %v", decoded, err)
		}
		if !bytes.Equal(data, before) {
			t.Fatal("modified original schema")
		}
	}
}
