package utils

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetValuePointer(t *testing.T) {
	type exampleType struct {
		v string
	}
	a := exampleType{v: "a"}
	p := GetValuePointer(a)
	require.Equal(t, "a", p.v)
}

func TestGetPointerValue(t *testing.T) {
	type exampleType struct {
		v string
	}
	p := &exampleType{v: "a"}
	a := GetPointerValue(p)
	require.Equal(t, "a", a.v)
}

// TestPathUnescape checks a path-encoded function name is decoded, and a bad encoding comes back as it is
// TestPathUnescape 检查路径编码的函数名能被解码，编码不合法时原样返回
func TestPathUnescape(t *testing.T) {
	raw := "github.com/yylego/zaplog/internal/examples/example1x/ZLG%e6%b5%8b%e9%9d%9eASCII%e8%b7%af%e5%be%84.TestZapLog"
	require.Equal(t, "github.com/yylego/zaplog/internal/examples/example1x/ZLG测非ASCII路径.TestZapLog", PathUnescape(raw))
	require.Equal(t, "bad%zz", PathUnescape("bad%zz"))
}

func TestZero(t *testing.T) {
	require.Equal(t, 0, Zero[int]())
	require.Equal(t, "", Zero[string]())
	require.Nil(t, Zero[*int]())
}

func TestRemoveDuplicate(t *testing.T) {
	a := []string{"a", "b", "c", "a", "b"}
	b := RemoveDuplicate(a)
	require.EqualValues(t, []string{"a", "b", "c"}, b)
}
