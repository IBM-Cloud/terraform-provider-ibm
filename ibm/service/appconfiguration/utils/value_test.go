// Copyright IBM Corp. 2021 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0
package utils

import (
	"testing"
)

func TestSuppressEquivalentValue(t *testing.T) {
	cases := []struct {
		name string
		old  string
		new  string
		want bool
	}{
		{
			name: "identical strings",
			old:  "hello",
			new:  "hello",
			want: true,
		},
		{
			name: "different strings",
			old:  "hello",
			new:  "world",
			want: false,
		},
		{
			name: "empty strings",
			old:  "",
			new:  "hello",
			want: false,
		},
		{
			name: "equivalent JSON formatting",
			old:  `{"a":"x","b":1}`,
			new:  "{\n  \"b\": 1,\n  \"a\": \"x\"\n}",
			want: true,
		},
		{
			name: "different JSON values",
			old:  `{"a":"x","b":1}`,
			new:  `{"a":"x","b":2}`,
			want: false,
		},
		{
			name: "YAML in config vs JSON from API",
			old:  `{"a":"x","b":1}`,
			new:  "b: 1\na: x\n",
			want: true,
		},
		{
			name: "different YAML values",
			old:  `{"a":"x","b":1}`,
			new:  "b: 2\na: x\n",
			want: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := SuppressEquivalentValue("value", tc.old, tc.new, nil); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
