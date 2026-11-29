package parser

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    []int
		wantErr bool
	}{
		{"one argument", []string{"2 1 3"}, []int{2, 1, 3}, false},
		{"several arguments", []string{"2", "1 3"}, []int{2, 1, 3}, false},
		{"negative numbers", []string{"-1 0 5"}, []int{-1, 0, 5}, false},
		{"no number", []string{""}, nil, false},
		{"not an integer", []string{"0 one 2 3"}, nil, true},
		{"duplicate", []string{"48213 48209 48215 48209"}, nil, true},
		{"too big", []string{"99999999999"}, nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
