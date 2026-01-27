//go:build ignore
// +build ignore

package mqtt

import (
	"reflect"
	"testing"
)

func TestDecodeRemainingLength_Vectors(t *testing.T) {
	tests := []struct {
		name       string
		data       []byte
		wantLen    int
		wantBytes  int
	}{
		{"0", []byte{0x00}, 0, 1},
		{"127", []byte{0x7F}, 127, 1},
		{"128", []byte{0x80, 0x01}, 128, 2},
		{"16383", []byte{0xFF, 0x7F}, 16383, 2},
		{"16384", []byte{0x80, 0x80, 0x01}, 16384, 3},
		{"2097151", []byte{0xFF, 0xFF, 0x7F}, 2097151, 3},
		{"incomplete", []byte{0x80}, 0, 0},
	}
	for _, tt := range tests {
		gotLen, gotBytes := decodeRemainingLength(tt.data)
		if gotLen != tt.wantLen || gotBytes != tt.wantBytes {
			t.Errorf("%s: got (len=%d, bytes=%d), want (len=%d, bytes=%d)", tt.name, gotLen, gotBytes, tt.wantLen, tt.wantBytes)
		}
	}
}

func TestEncodeRemainingLength_Vectors(t *testing.T) {
	tests := []struct {
		name string
		in   int
		out  []byte
	}{
		{"0", 0, []byte{0x00}},
		{"127", 127, []byte{0x7F}},
		{"128", 128, []byte{0x80, 0x01}},
		{"16383", 16383, []byte{0xFF, 0x7F}},
		{"16384", 16384, []byte{0x80, 0x80, 0x01}},
		{"2097151", 2097151, []byte{0xFF, 0xFF, 0x7F}},
	}
	for _, tt := range tests {
		got := encodeRemainingLength(tt.in)
		if !reflect.DeepEqual(got, tt.out) {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.out)
		}
	}
}

func TestEncodeDecodeRemainingLength_Roundtrip(t *testing.T) {
	cases := []int{0, 1, 127, 128, 255, 256, 16383, 16384, 2097151}
	for _, n := range cases {
		enc := encodeRemainingLength(n)
		dec, used := decodeRemainingLength(enc)
		if dec != n || used != len(enc) {
			t.Errorf("n=%d: roundtrip dec=%d used=%d encLen=%d", n, dec, used, len(enc))
		}
	}
}

func TestTopicMatches_Basic(t *testing.T) {
	tests := []struct {
		sub, pub string
		want    bool
	}{
		{"home/living/temperature", "home/living/temperature", true},
		{"home/living/temperature", "home/bedroom/temperature", false},
		{"home/+/temperature", "home/living/temperature", true},
		{"home/+/temperature", "home/living/sensor/temperature", false},
		{"#", "any/topic/here", true},
		{"home/#", "home/living/temperature", true},
		{"office/#", "home/living/temperature", false},
		{"home/+/temperature/#", "home/living/temperature/s1", true},
	}
	for _, tt := range tests {
		if got := topicMatches(tt.sub, tt.pub); got != tt.want {
			t.Errorf("topicMatches(%q,%q)=%v want %v", tt.sub, tt.pub, got, tt.want)
		}
	}
}
































































































































































































































}	}		})			}				t.Errorf("topicMatches(%q, %q) = %v, want %v", tt.subTopic, tt.pubTopic, got, tt.wantMatch)			if got != tt.wantMatch {			got := topicMatches(tt.subTopic, tt.pubTopic)		t.Run(tt.name, func(t *testing.T) {	for _, tt := range tests {	}		},			wantMatch: true,			pubTopic:  "any/topic/here",			subTopic:  "#",			name:      "Root level multi wildcard",		{		},			wantMatch: true,			pubTopic:  "home",			subTopic:  "+",			name:      "Single level topic with single wildcard",		{		},			wantMatch: true,			pubTopic:  "",			subTopic:  "",			name:      "Empty topic",		{		// 边界情况		},			wantMatch: false,			pubTopic:  "home/livingroom/temperature/sensor1",			subTopic:  "home/+/humidity/#",			name:      "Mixed wildcards - no match",		{		},			wantMatch: true,			pubTopic:  "home/livingroom/temperature/sensor1",			subTopic:  "home/+/temperature/#",			name:      "Mixed wildcards",		{		// 混合通配符		},			wantMatch: false,			pubTopic:  "home/livingroom/temperature",			subTopic:  "office/#",			name:      "Multi level wildcard - no match different tree",		{		},			wantMatch: true,			pubTopic:  "home/livingroom/temperature/sensor1",			subTopic:  "home/livingroom/#",			name:      "Multi level wildcard - match deeper subtree",		{		},			wantMatch: true,			pubTopic:  "home/livingroom/temperature",			subTopic:  "home/#",			name:      "Multi level wildcard - match subtree",		{		},			wantMatch: true,			pubTopic:  "home/livingroom/temperature",			subTopic:  "#",			name:      "Multi level wildcard - match all",		{		// 多层通配符 '#'		},			wantMatch: false,			pubTopic:  "home/livingroom/sensor/temperature",			subTopic:  "home/+/temperature",			name:      "Single level wildcard - no match (too many levels)",		{		},			wantMatch: true,			pubTopic:  "home/livingroom/temperature",			subTopic:  "+/+/temperature",			name:      "Single level wildcard - multiple matches",		{		},			wantMatch: true,			pubTopic:  "home/livingroom/temperature",			subTopic:  "home/+/temperature",			name:      "Single level wildcard - match",		{		// 单层通配符 '+'		},			wantMatch: false,			pubTopic:  "home/bedroom/temperature",			subTopic:  "home/livingroom/temperature",			name:      "No match",		{		},			wantMatch: true,			pubTopic:  "home/livingroom/temperature",			subTopic:  "home/livingroom/temperature",			name:      "Exact match",		{		// 精确匹配	}{		wantMatch bool		pubTopic  string		subTopic  string		name      string	tests := []struct {func TestTopicMatches(t *testing.T) {}	}		}			t.Errorf("Bytes used mismatch for %d: got %d, want %d", length, bytesUsed, len(encoded))		if bytesUsed != len(encoded) {		}			t.Errorf("Encode/Decode roundtrip failed for %d: got %d", length, decoded)		if decoded != length {		decoded, bytesUsed := decodeRemainingLength(encoded)		encoded := encodeRemainingLength(length)	for _, length := range tests {	tests := []int{0, 1, 127, 128, 255, 256, 16383, 16384, 2097151}func TestEncodeDecodeRemainingLength(t *testing.T) {}	}		})			}				}					return					t.Errorf("encodeRemainingLength() = %v, want %v", got, tt.want)				if got[i] != tt.want[i] {			for i := range got {			}				return				t.Errorf("encodeRemainingLength() = %v, want %v", got, tt.want)			if len(got) != len(tt.want) {			got := encodeRemainingLength(tt.length)		t.Run(tt.name, func(t *testing.T) {	for _, tt := range tests {	}		},			want:   []byte{0xFF, 0xFF, 0x7F},			length: 2097151,			name:   "2097151",		{		},			want:   []byte{0x80, 0x80, 0x01},			length: 16384,			name:   "16384",		{		},			want:   []byte{0xFF, 0x7F},			length: 16383,			name:   "16383",		{		},			want:   []byte{0x80, 0x01},			length: 128,			name:   "128",		{		},			want:   []byte{0x7F},			length: 127,			name:   "127",		{		},			want:   []byte{0x00},			length: 0,			name:   "0",		{	}{		want   []byte		length int		name   string	tests := []struct {func TestEncodeRemainingLength(t *testing.T) {}	}		})			}				t.Errorf("decodeRemainingLength() bytes = %v, want %v", gotBytes, tt.wantBytes)			if gotBytes != tt.wantBytes {			}				t.Errorf("decodeRemainingLength() length = %v, want %v", gotLength, tt.wantLength)			if gotLength != tt.wantLength {			gotLength, gotBytes := decodeRemainingLength(tt.data)		t.Run(tt.name, func(t *testing.T) {	for _, tt := range tests {	}		},			wantBytes:  0,			wantLength: 0,			data:       []byte{0x80},			name:       "Incomplete data",		{		},			wantBytes:  3,			wantLength: 2097151,			data:       []byte{0xFF, 0xFF, 0x7F, 0x00},			name:       "Four bytes - 2097151",		{		},			wantBytes:  3,			wantLength: 16384,			data:       []byte{0x80, 0x80, 0x01},			name:       "Three bytes - 16384",		{		},			wantBytes:  2,			wantLength: 16383,			data:       []byte{0xFF, 0x7F},			name:       "Two bytes - 16383",		{		},			wantBytes:  2,			wantLength: 128,			data:       []byte{0x80, 0x01},			name:       "Two bytes - 128",		{		},			wantBytes:  1,			wantLength: 127,