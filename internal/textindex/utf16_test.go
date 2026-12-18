package textindex

import (
	"reflect"
	"testing"
)

func TestUTF16(t *testing.T) {
	if got := UTF16Offsets("a😀界"); !reflect.DeepEqual(got, []int{0, 1, -1, 5, 8}) {
		t.Fatal(got)
	}
	if _, ok := ByteToUTF16("😀", 1); ok {
		t.Fatal("inside scalar accepted")
	}
}
